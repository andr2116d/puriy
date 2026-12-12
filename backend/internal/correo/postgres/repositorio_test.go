package postgres_test

import (
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/andr2116d/puriy/backend/internal/basedatos/basedatosprueba"
	caja "github.com/andr2116d/puriy/backend/internal/caja/dominio"
	"github.com/andr2116d/puriy/backend/internal/correo/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/correo/dominio"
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
		t1 AS (INSERT INTO terminales (nombre, ciudad) VALUES ('Terminal Lima', 'Lima') RETURNING id),
		t2 AS (INSERT INTO terminales (nombre, ciudad) VALUES ('Terminal Trujillo', 'Trujillo') RETURNING id),
		paradas AS (INSERT INTO paradas (ruta_id, orden, terminal_id, minutos_desde_anterior)
			SELECT ruta.id, 1, t1.id, 0 FROM ruta, t1 UNION ALL SELECT ruta.id, 2, t2.id, 540 FROM ruta, t2),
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
				reservada, err := repo.Reservar(t.Context(), aplicacion.AvisoDeVenta, venta, ahora)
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
		if err := repo.Soltar(t.Context(), aplicacion.AvisoDeVenta, venta); err != nil {
			t.Fatalf("Soltar() = %v", err)
		}
		reservada, err := repo.Reservar(t.Context(), aplicacion.AvisoDeVenta, venta, ahora)
		if err != nil || !reservada {
			t.Errorf("Reservar() = %t, %v; quiere true", reservada, err)
		}
	})
}

func TestDatosDeAnulacion(t *testing.T) {
	pool, repo, venta := conVenta(t)
	ejecutar := func(sql string, argumentos ...any) {
		t.Helper()
		if _, err := pool.Exec(t.Context(), sql, argumentos...); err != nil {
			t.Fatalf("Exec(%q) = %v", sql, err)
		}
	}

	t.Run("una venta que sigue vigente no tiene aviso de anulación", func(t *testing.T) {
		if _, err := repo.DatosDeAnulacion(t.Context(), venta); !errors.Is(err, aplicacion.ErrVentaNoExiste) {
			t.Errorf("DatosDeAnulacion() = %v, quiere ErrVentaNoExiste", err)
		}
	})

	ejecutar("INSERT INTO anulaciones (venta_id, motivo, hecho_por) VALUES ($1, 'no viaja', 'supervisor-1')", venta)
	ejecutar(`INSERT INTO asientos_anulados (venta_id, salida_id, asiento, origen, destino, precio_centimos)
		SELECT id, salida_id, 7, 1, 2, 4500 FROM ventas`)

	t.Run("espera la nota de crédito", func(t *testing.T) {
		conComprobante(t, pool, venta, "boleta", "emitido")
		datos, err := repo.DatosDeAnulacion(t.Context(), venta)
		if err != nil || datos.Nota.Emitido {
			t.Errorf("DatosDeAnulacion() = (%+v, %v), quiere la nota sin emitir", datos, err)
		}
	})

	conComprobante(t, pool, venta, "nota_credito", "emitido")
	quiere := aplicacion.DatosDeAnulacion{
		Contacto: []byte("contacto cifrado"),
		Anulacion: dominio.Anulacion{
			Codigo: "ABC234", Origen: "Lima", Destino: "Trujillo", Sale: time.Date(2027, 1, 11, 1, 0, 0, 0, time.UTC), Asientos: []int{7},
			MontoCentimos: 45_00, Medio: caja.EnLinea,
		},
		Nota: aplicacion.ComprobanteDeVenta{Tipo: "nota_credito", Codigo: "B001-24", PDF: "ventas/" + venta + "/B001-24.pdf", Emitido: true},
	}
	comparar := func(t *testing.T) {
		t.Helper()
		datos, err := repo.DatosDeAnulacion(t.Context(), venta)
		if err != nil {
			t.Fatalf("DatosDeAnulacion() = %v", err)
		}
		if diff := cmp.Diff(quiere, datos, cmpopts.EquateApproxTime(0)); diff != "" {
			t.Errorf("DatosDeAnulacion() (-quiere +obtenido):\n%s", diff)
		}
	}

	t.Run("lo cobrado en línea sigue pendiente hasta que la pasarela lo devuelve", func(t *testing.T) {
		comparar(t)
		ejecutar("UPDATE pagos SET estado = 'devuelto'")
		quiere.Anulacion.Devuelto = true
		comparar(t)
	})

	t.Run("el efectivo se devuelve en la terminal de la caja de donde salió", func(t *testing.T) {
		ejecutar("UPDATE pagos SET medio = 'efectivo'")
		ejecutar(`WITH caja AS (INSERT INTO cajas (agente, terminal_id, inicial_centimos)
				SELECT 'rosa', id, 10000 FROM terminales WHERE ciudad = 'Trujillo' RETURNING id)
			INSERT INTO devoluciones_en_caja (venta_id, caja_id, monto_centimos) SELECT $1, id, 4500 FROM caja`, venta)
		quiere.Anulacion.Medio, quiere.Anulacion.Terminal = caja.Efectivo, "Terminal Trujillo"
		comparar(t)
	})

	t.Run("los dos correos de una venta se anotan por separado", func(t *testing.T) {
		for _, aviso := range []aplicacion.Aviso{aplicacion.AvisoDeVenta, aplicacion.AvisoDeAnulacion} {
			if reservada, err := repo.Reservar(t.Context(), aviso, venta, ahora); err != nil || !reservada {
				t.Errorf("Reservar(%d) = %t, %v; quiere true", aviso, reservada, err)
			}
		}
		if err := repo.Soltar(t.Context(), aplicacion.AvisoDeAnulacion, venta); err != nil {
			t.Fatalf("Soltar() = %v", err)
		}
		if reservada, err := repo.Reservar(t.Context(), aplicacion.AvisoDeVenta, venta, ahora); err != nil || reservada {
			t.Errorf("Reservar() el de la compra = %t, %v; quiere false", reservada, err)
		}
	})
}
