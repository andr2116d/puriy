package postgres_test

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/andr2116d/puriy/backend/internal/basedatos/basedatosprueba"
	"github.com/andr2116d/puriy/backend/internal/comprobante/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/comprobante/dominio"
	"github.com/andr2116d/puriy/backend/internal/comprobante/postgres"
)

var ahora = time.Date(2027, 1, 5, 10, 30, 0, 0, time.UTC)

// conVentas guarda una salida Lima - Trujillo - Piura y una venta de dos asientos de Lima a Piura
// por cada número pedido.
func conVentas(t *testing.T, cuantas int) (*pgxpool.Pool, *postgres.Repositorio, []string) {
	t.Helper()
	pool := basedatosprueba.Migrada(t).API
	id := func(sql string, argumentos ...any) (id string) {
		t.Helper()
		if err := pool.QueryRow(t.Context(), sql, argumentos...).Scan(&id); err != nil {
			t.Fatalf("QueryRow(%q) = %v", sql, err)
		}
		return id
	}
	ruta := id("INSERT INTO rutas (nombre) VALUES ('Lima - Piura') RETURNING id::text")
	for i, ciudad := range []string{"Lima", "Trujillo", "Piura"} {
		terminal := id("INSERT INTO terminales (nombre, ciudad) VALUES ('Terminal ' || $1::text, $1) RETURNING id::text", ciudad)
		id("INSERT INTO paradas (ruta_id, orden, terminal_id, minutos_desde_anterior) VALUES ($1::bigint, $2, $3::bigint, $4) RETURNING ruta_id::text", ruta, i+1, terminal, min(i, 1)*240)
	}
	bus := id("INSERT INTO buses (placa) VALUES ('ABC-123') RETURNING id::text")
	salida := id("INSERT INTO salidas (ruta_id, bus_id, sale_en, llega_en) VALUES ($1::bigint, $2::bigint, '2027-01-10 20:00-05', '2027-01-11 12:00-05') RETURNING id::text", ruta, bus)
	ventas := make([]string, cuantas)
	for i := range ventas {
		pago := id(`INSERT INTO pagos (compra_id, titular, salida_id, origen, destino, monto_centimos, estado, detalle)
			VALUES (gen_random_uuid(), 'sub-1', $1::bigint, 1, 3, 9000, 'aprobado', '{}') RETURNING id::text`, salida)
		ventas[i] = id(`INSERT INTO ventas (codigo, pago_id, salida_id, origen, destino, titular, total_centimos, contacto)
			VALUES ($1, $2::uuid, $3::bigint, 1, 3, 'sub-1', 9000, 'contacto') RETURNING id::text`, fmt.Sprintf("ABC%03d", i), pago, salida)
		for _, asiento := range []int{2*i + 2, 2*i + 1} {
			id(`INSERT INTO asientos_vendidos (salida_id, asiento, origen, destino, venta_id, precio_centimos, datos)
				VALUES ($1::bigint, $2, 1, 3, $3::uuid, $4, $5) RETURNING venta_id::text`, salida, asiento, ventas[i], 4000+asiento, fmt.Sprintf("pasajero %d", asiento))
		}
	}
	return pool, postgres.NuevoRepositorio(pool), ventas
}

func TestVenta(t *testing.T) {
	pool, repo, ventas := conVentas(t, 2)

	t.Run("lee el tramo, el contacto y los asientos en orden", func(t *testing.T) {
		venta, err := repo.Venta(t.Context(), ventas[0])
		if err != nil {
			t.Fatalf("Venta() = %v", err)
		}
		quiere := aplicacion.Venta{
			ID: ventas[0], Origen: "Lima", Destino: "Piura", Contacto: []byte("contacto"),
			Asientos: []aplicacion.Asiento{
				{Numero: 1, PrecioCentimos: 4001, Datos: []byte("pasajero 1")},
				{Numero: 2, PrecioCentimos: 4002, Datos: []byte("pasajero 2")},
			},
		}
		if diff := cmp.Diff(quiere, venta); diff != "" {
			t.Errorf("Venta() (-quiere +obtiene):\n%s", diff)
		}
	})

	t.Run("una venta anulada conserva sus asientos para la nota de crédito", func(t *testing.T) {
		anulada := ventas[1]
		if _, err := pool.Exec(t.Context(), "INSERT INTO anulaciones (venta_id, motivo, hecho_por) VALUES ($1::uuid, 'no viaja', 'supervisor-1')", anulada); err != nil {
			t.Fatalf("anular la venta: %v", err)
		}
		// Como lo hace la anulación: el asiento sale de los vendidos y su copia queda en los anulados.
		if _, err := pool.Exec(t.Context(), `WITH vendidos AS (
				DELETE FROM asientos_vendidos WHERE venta_id = $1::uuid
				RETURNING venta_id, salida_id, asiento, origen, destino, precio_centimos, huella, datos)
			INSERT INTO asientos_anulados (venta_id, salida_id, asiento, origen, destino, precio_centimos, huella, datos)
			SELECT venta_id, salida_id, asiento, origen, destino, precio_centimos, huella, datos FROM vendidos`, anulada); err != nil {
			t.Fatalf("mover los asientos: %v", err)
		}

		venta, err := repo.Venta(t.Context(), anulada)
		if err != nil {
			t.Fatalf("Venta() = %v", err)
		}
		quiere := aplicacion.Venta{
			ID: anulada, Origen: "Lima", Destino: "Piura", Contacto: []byte("contacto"),
			Asientos: []aplicacion.Asiento{
				{Numero: 3, PrecioCentimos: 4003, Datos: []byte("pasajero 3")},
				{Numero: 4, PrecioCentimos: 4004, Datos: []byte("pasajero 4")},
			},
		}
		if diff := cmp.Diff(quiere, venta); diff != "" {
			t.Errorf("Venta() (-quiere +obtiene):\n%s", diff)
		}
	})

	t.Run("una venta que no existe", func(t *testing.T) {
		for _, id := range []string{"0190a1b2-0000-7000-8000-000000000009", "no-es-uuid"} {
			if _, err := repo.Venta(t.Context(), id); !errors.Is(err, aplicacion.ErrVentaNoExiste) {
				t.Errorf("Venta(%q) = %v, quiere ErrVentaNoExiste", id, err)
			}
		}
	})
}

// El mismo evento procesado dos veces, incluso a la vez, deja un solo comprobante.
func TestReservarDosVecesLaMismaVenta(t *testing.T) {
	pool, repo, ventas := conVentas(t, 1)

	var grupo sync.WaitGroup
	numeros := make([]int, 2)
	for i := range numeros {
		grupo.Go(func() {
			c, err := repo.Reservar(t.Context(), ventas[0], dominio.Boleta, "B001", ahora)
			if err != nil {
				t.Errorf("Reservar() = %v", err)
			}
			numeros[i] = c.Numero
		})
	}
	grupo.Wait()

	if numeros[0] != 1 || numeros[1] != 1 {
		t.Errorf("números = %v, quiere los dos en 1", numeros)
	}
	var comprobantes, ultimo int
	if err := pool.QueryRow(t.Context(), "SELECT (SELECT count(*) FROM comprobantes), (SELECT ultimo FROM series WHERE serie = 'B001')").Scan(&comprobantes, &ultimo); err != nil {
		t.Fatal(err)
	}
	if comprobantes != 1 || ultimo != 1 {
		t.Errorf("comprobantes %d y último número %d, quiere 1 y 1", comprobantes, ultimo)
	}
}

// Veinte ventas a la vez usan los números 1 a 20 de la serie, sin repetir ni saltar.
func TestReservarVeinteVentasALaVez(t *testing.T) {
	_, repo, ventas := conVentas(t, 20)

	var grupo sync.WaitGroup
	var candado sync.Mutex
	var numeros []int
	for _, venta := range ventas {
		grupo.Go(func() {
			c, err := repo.Reservar(t.Context(), venta, dominio.Boleta, "B001", ahora)
			if err != nil {
				t.Errorf("Reservar(%s) = %v", venta, err)
				return
			}
			candado.Lock()
			defer candado.Unlock()
			numeros = append(numeros, c.Numero)
		})
	}
	grupo.Wait()

	slices.Sort(numeros)
	quiere := make([]int, 20)
	for i := range quiere {
		quiere[i] = i + 1
	}
	if diff := cmp.Diff(quiere, numeros); diff != "" {
		t.Errorf("números (-quiere +obtiene):\n%s", diff)
	}
}

func TestReservar(t *testing.T) {
	_, repo, ventas := conVentas(t, 2)

	t.Run("nace en emisión con la fecha de la reserva", func(t *testing.T) {
		c, err := repo.Reservar(t.Context(), ventas[0], dominio.Factura, "F001", ahora)
		if err != nil {
			t.Fatalf("Reservar() = %v", err)
		}
		quiere := dominio.Comprobante{ID: c.ID, VentaID: ventas[0], Tipo: dominio.Factura, Serie: "F001", Numero: 1, Estado: dominio.EnEmision, Fecha: ahora}
		if diff := cmp.Diff(quiere, c); diff != "" || c.ID == "" {
			t.Errorf("Reservar() (-quiere +obtiene):\n%s", diff)
		}
	})

	t.Run("cada serie lleva su propia cuenta", func(t *testing.T) {
		c, err := repo.Reservar(t.Context(), ventas[1], dominio.Boleta, "B001", ahora)
		if err != nil || c.Numero != 1 {
			t.Errorf("Reservar() = B001-%d, %v; quiere B001-1", c.Numero, err)
		}
	})

	t.Run("la nota de crédito toma el siguiente número de la serie", func(t *testing.T) {
		c, err := repo.Reservar(t.Context(), ventas[0], dominio.NotaCredito, "F001", ahora)
		if err != nil || c.Tipo != dominio.NotaCredito || c.Numero != 2 {
			t.Errorf("Reservar() = %s F001-%d, %v; quiere nota_credito F001-2", c.Tipo, c.Numero, err)
		}
	})

	t.Run("una venta que no existe no toca la serie", func(t *testing.T) {
		if _, err := repo.Reservar(t.Context(), "0190a1b2-0000-7000-8000-000000000009", dominio.Boleta, "B001", ahora); !errors.Is(err, aplicacion.ErrVentaNoExiste) {
			t.Errorf("Reservar() = %v, quiere ErrVentaNoExiste", err)
		}
		c, err := repo.Reservar(t.Context(), ventas[1], dominio.NotaCredito, "B001", ahora)
		if err != nil || c.Numero != 2 {
			t.Errorf("siguiente de B001 = %d, %v; quiere 2", c.Numero, err)
		}
	})
}

func TestMarcarEmitido(t *testing.T) {
	_, repo, ventas := conVentas(t, 1)
	if _, err := repo.Comprobante(t.Context(), ventas[0]); !errors.Is(err, aplicacion.ErrSinComprobante) {
		t.Errorf("Comprobante() antes de reservar = %v, quiere ErrSinComprobante", err)
	}
	reservado, err := repo.Reservar(t.Context(), ventas[0], dominio.Boleta, "B001", ahora)
	if err != nil {
		t.Fatalf("Reservar() = %v", err)
	}

	if err := repo.MarcarEmitido(t.Context(), reservado.ID, reservado.Claves(), ahora.Add(time.Minute)); err != nil {
		t.Fatalf("MarcarEmitido() = %v", err)
	}

	c, err := repo.Comprobante(t.Context(), ventas[0])
	if err != nil || c.Estado != dominio.Emitido || c.Codigo() != "B001-1" {
		t.Errorf("Comprobante() = %s %s, %v; quiere B001-1 emitido", c.Codigo(), c.Estado, err)
	}
	otra, err := repo.Reservar(t.Context(), ventas[0], dominio.Boleta, "B001", ahora)
	if err != nil || otra.Estado != dominio.Emitido || otra.Numero != 1 {
		t.Errorf("Reservar() tras emitir = %s %s, %v; quiere el mismo B001-1 emitido", otra.Codigo(), otra.Estado, err)
	}
}

func TestMarcarEmitidoAvisaUnaSolaVez(t *testing.T) {
	pool, repo, ventas := conVentas(t, 1)
	reservado, err := repo.Reservar(t.Context(), ventas[0], dominio.Boleta, "B001", ahora)
	if err != nil {
		t.Fatalf("Reservar() = %v", err)
	}
	avisos := func() (cuantos int, datos string) {
		t.Helper()
		err := pool.QueryRow(t.Context(), `SELECT count(*), coalesce(max(datos::text), '') FROM eventos
			WHERE tema = 'ventas' AND tipo = 'ComprobanteEmitido' AND grupo = $1`, ventas[0]).Scan(&cuantos, &datos)
		if err != nil {
			t.Fatalf("leer los avisos: %v", err)
		}
		return cuantos, datos
	}

	for range 2 {
		if err := repo.MarcarEmitido(t.Context(), reservado.ID, reservado.Claves(), ahora.Add(time.Minute)); err != nil {
			t.Fatalf("MarcarEmitido() = %v", err)
		}
	}

	cuantos, datos := avisos()
	if cuantos != 1 {
		t.Errorf("avisos = %d, quiere 1: emitir otra vez no avisa de nuevo", cuantos)
	}
	for _, parte := range []string{ventas[0], `"tipo": "boleta"`, reservado.Claves().PDF} {
		if !strings.Contains(datos, parte) {
			t.Errorf("datos del aviso = %s, quiere que lleven %s", datos, parte)
		}
	}
}

func TestMarcarEmitidaLaNotaDeCreditoAvisaConSuTipo(t *testing.T) {
	pool, repo, ventas := conVentas(t, 1)
	for _, tipo := range []dominio.Tipo{dominio.Boleta, dominio.NotaCredito} {
		c, err := repo.Reservar(t.Context(), ventas[0], tipo, "B001", ahora)
		if err != nil {
			t.Fatalf("Reservar(%s) = %v", tipo, err)
		}
		if err := repo.MarcarEmitido(t.Context(), c.ID, c.Claves(), ahora.Add(time.Minute)); err != nil {
			t.Fatalf("MarcarEmitido(%s) = %v", tipo, err)
		}
	}

	var tipos []string
	err := pool.QueryRow(t.Context(), `SELECT array_agg(datos->>'tipo' ORDER BY orden) FROM eventos
		WHERE tipo = 'ComprobanteEmitido' AND grupo = $1`, ventas[0]).Scan(&tipos)
	if err != nil {
		t.Fatalf("leer los avisos: %v", err)
	}
	if diff := cmp.Diff([]string{"boleta", "nota_credito"}, tipos); diff != "" {
		t.Errorf("tipos avisados (-quiere +obtenido):\n%s", diff)
	}
}
