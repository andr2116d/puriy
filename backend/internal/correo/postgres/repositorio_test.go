package postgres_test

import (
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/andr2116d/puriy/backend/internal/basedatos/basedatosprueba"
	"github.com/andr2116d/puriy/backend/internal/correo/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/correo/postgres"
)

var _ aplicacion.Ventas = (*postgres.Repositorio)(nil)

var ahora = time.Date(2027, 1, 9, 12, 0, 0, 0, time.UTC)

// conVenta guarda una venta de Lima a Trujillo con su contacto y devuelve su id.
func conVenta(t *testing.T) (*pgxpool.Pool, *postgres.Repositorio, string) {
	t.Helper()
	pool := basedatosprueba.Migrada(t).API
	var venta string
	err := pool.QueryRow(t.Context(), `WITH
		ruta AS (INSERT INTO rutas (nombre) VALUES ('Lima - Trujillo') RETURNING id),
		bus AS (INSERT INTO buses (placa) VALUES ('ABC-123') RETURNING id),
		salida AS (INSERT INTO salidas (ruta_id, bus_id, sale_en, llega_en)
			SELECT ruta.id, bus.id, '2027-01-10 20:00-05', '2027-01-11 05:00-05' FROM ruta, bus RETURNING id),
		pago AS (INSERT INTO pagos (compra_id, titular, salida_id, origen, destino, monto_centimos, estado, detalle)
			SELECT gen_random_uuid(), 'sub-1', salida.id, 1, 2, 4500, 'aprobado', '{}' FROM salida RETURNING id, salida_id)
		INSERT INTO ventas (codigo, pago_id, salida_id, origen, destino, titular, total_centimos, contacto)
		SELECT 'ABC234', pago.id, pago.salida_id, 1, 2, 'sub-1', 4500, 'contacto cifrado' FROM pago RETURNING id::text`).Scan(&venta)
	if err != nil {
		t.Fatalf("guardar la venta: %v", err)
	}
	return pool, postgres.NuevoRepositorio(pool), venta
}

func conComprobante(t *testing.T, pool *pgxpool.Pool, venta, tipo, estado string) {
	t.Helper()
	const sql = `INSERT INTO comprobantes (venta_id, tipo, serie, numero, estado, pdf, xml, constancia, emitido_en)
		VALUES ($1::uuid, $2, 'B001', $3::int, $4::text,
			CASE WHEN $4::text = 'emitido' THEN 'ventas/' || $1::text || '/B001-' || $3::int || '.pdf' ELSE '' END,
			CASE WHEN $4::text = 'emitido' THEN 'x.xml' ELSE '' END,
			CASE WHEN $4::text = 'emitido' THEN 'c.xml' ELSE '' END,
			CASE WHEN $4::text = 'emitido' THEN now() END)`
	numero := map[string]int{"boleta": 23, "nota_credito": 24}[tipo]
	if _, err := pool.Exec(t.Context(), sql, venta, tipo, numero, estado); err != nil {
		t.Fatalf("guardar el comprobante: %v", err)
	}
}

func TestDatos(t *testing.T) {
	t.Run("lee el contacto y la boleta emitida con su PDF", func(t *testing.T) {
		pool, repo, venta := conVenta(t)
		conComprobante(t, pool, venta, "boleta", "emitido")
		conComprobante(t, pool, venta, "nota_credito", "emitido")

		datos, err := repo.Datos(t.Context(), venta)
		if err != nil {
			t.Fatalf("Datos() = %v", err)
		}
		quiere := aplicacion.DatosDeVenta{
			Contacto:    []byte("contacto cifrado"),
			Comprobante: aplicacion.ComprobanteDeVenta{Tipo: "boleta", Codigo: "B001-23", PDF: "ventas/" + venta + "/B001-23.pdf", Emitido: true},
		}
		if diff := cmp.Diff(quiere, datos); diff != "" {
			t.Errorf("Datos() (-quiere +obtenido):\n%s", diff)
		}
	})

	t.Run("un comprobante en emisión todavía no cuenta", func(t *testing.T) {
		pool, repo, venta := conVenta(t)
		conComprobante(t, pool, venta, "boleta", "en_emision")

		datos, err := repo.Datos(t.Context(), venta)
		if err != nil || datos.Comprobante.Emitido {
			t.Errorf("Datos() = %+v, %v; quiere el comprobante sin emitir", datos.Comprobante, err)
		}
	})

	t.Run("sin comprobante tampoco", func(t *testing.T) {
		_, repo, venta := conVenta(t)

		datos, err := repo.Datos(t.Context(), venta)
		if err != nil || datos.Comprobante.Emitido {
			t.Errorf("Datos() = %+v, %v; quiere el comprobante sin emitir", datos.Comprobante, err)
		}
	})

	t.Run("una venta que no existe es un error", func(t *testing.T) {
		_, repo, _ := conVenta(t)

		if _, err := repo.Datos(t.Context(), "no-es-un-uuid"); !errors.Is(err, aplicacion.ErrVentaNoExiste) {
			t.Errorf("Datos() = %v, quiere ErrVentaNoExiste", err)
		}
	})
}

func TestReservarYSoltar(t *testing.T) {
	_, repo, venta := conVenta(t)

	t.Run("diez a la vez: solo una reserva el correo", func(t *testing.T) {
		var (
			wg       sync.WaitGroup
			mu       sync.Mutex
			ganadas  int
			fallidas []error
		)
		for range 10 {
			wg.Go(func() {
				reservada, err := repo.Reservar(t.Context(), venta, ahora)
				mu.Lock()
				defer mu.Unlock()
				if err != nil {
					fallidas = append(fallidas, err)
				}
				if reservada {
					ganadas++
				}
			})
		}
		wg.Wait()
		if ganadas != 1 || len(fallidas) != 0 {
			t.Errorf("reservas = %d, errores %v; quiere una sola y ningún error", ganadas, fallidas)
		}
	})

	t.Run("soltada, se puede volver a reservar", func(t *testing.T) {
		if err := repo.Soltar(t.Context(), venta); err != nil {
			t.Fatalf("Soltar() = %v", err)
		}
		reservada, err := repo.Reservar(t.Context(), venta, ahora)
		if err != nil || !reservada {
			t.Errorf("Reservar() = %t, %v; quiere true", reservada, err)
		}
	})
}
