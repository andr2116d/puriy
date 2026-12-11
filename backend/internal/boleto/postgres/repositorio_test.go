package postgres_test

import (
	"errors"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/andr2116d/puriy/backend/internal/basedatos/basedatosprueba"
	"github.com/andr2116d/puriy/backend/internal/boleto/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/boleto/postgres"
)

var ahora = time.Date(2027, 1, 5, 10, 30, 0, 0, time.UTC)

// conVenta guarda una salida Lima - Trujillo - Piura que en Trujillo embarca en otra terminal, y una
// venta de Trujillo a Piura con un asiento en cada piso.
func conVenta(t *testing.T) (*pgxpool.Pool, *postgres.Repositorio, string) {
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
	otra := id("INSERT INTO terminales (nombre, ciudad) VALUES ('Terminal Trujillo Norte', 'Trujillo') RETURNING id::text")
	bus := id("INSERT INTO buses (placa) VALUES ('ABC-123') RETURNING id::text")
	id("INSERT INTO pisos (bus_id, numero, tipo_asiento) VALUES ($1::bigint, 1, 'Cama 160°'), ($1::bigint, 2, 'Semicama') RETURNING bus_id::text", bus)
	id("INSERT INTO asientos (bus_id, numero, piso, fila, columna) VALUES ($1::bigint, 3, 1, 1, 1), ($1::bigint, 41, 2, 1, 1) RETURNING bus_id::text", bus)
	salida := id("INSERT INTO salidas (ruta_id, bus_id, sale_en, llega_en) VALUES ($1::bigint, $2::bigint, '2027-01-10 20:00-05', '2027-01-11 12:00-05') RETURNING id::text", ruta, bus)
	id("INSERT INTO terminales_de_salida (salida_id, orden, terminal_id) VALUES ($1::bigint, 2, $2::bigint) RETURNING salida_id::text", salida, otra)
	pago := id(`INSERT INTO pagos (compra_id, titular, salida_id, origen, destino, monto_centimos, estado, detalle)
		VALUES (gen_random_uuid(), 'sub-1', $1::bigint, 2, 3, 9000, 'aprobado', '{}') RETURNING id::text`, salida)
	venta := id(`INSERT INTO ventas (codigo, pago_id, salida_id, origen, destino, titular, total_centimos, contacto)
		VALUES ('K7Q2MP', $1::uuid, $2::bigint, 2, 3, 'sub-1', 9000, 'contacto') RETURNING id::text`, pago, salida)
	for _, asiento := range []int{41, 3} {
		id(`INSERT INTO asientos_vendidos (salida_id, asiento, origen, destino, venta_id, precio_centimos, datos)
			VALUES ($1::bigint, $2, 2, 3, $3::uuid, $4, 'pasajero') RETURNING venta_id::text`, salida, asiento, venta, 4000+asiento)
	}
	return pool, postgres.NuevoRepositorio(pool), venta
}

func contar(t *testing.T, pool *pgxpool.Pool, sql string, argumentos ...any) (n int) {
	t.Helper()
	if err := pool.QueryRow(t.Context(), sql, argumentos...).Scan(&n); err != nil {
		t.Fatalf("QueryRow(%q) = %v", sql, err)
	}
	return n
}

func TestVenta(t *testing.T) {
	_, repo, venta := conVenta(t)

	t.Run("lee el tramo, la terminal donde sube y los asientos en orden", func(t *testing.T) {
		obtenida, err := repo.Venta(t.Context(), venta)
		if err != nil {
			t.Fatalf("Venta() = %v", err)
		}
		quiere := aplicacion.Venta{
			ID: venta, Codigo: "K7Q2MP", Origen: "Trujillo", Destino: "Piura", Terminal: "Terminal Trujillo Norte",
			Sale: time.Date(2027, 1, 11, 5, 0, 0, 0, time.UTC),
			Asientos: []aplicacion.Asiento{
				{Numero: 3, Piso: 1, Servicio: "Cama 160°", PrecioCentimos: 4003, Datos: []byte("pasajero")},
				{Numero: 41, Piso: 2, Servicio: "Semicama", PrecioCentimos: 4041, Datos: []byte("pasajero")},
			},
		}
		if diff := cmp.Diff(quiere, obtenida, cmp.Comparer(func(a, b time.Time) bool { return a.Equal(b) })); diff != "" {
			t.Errorf("Venta() (-quiere +obtenida):\n%s", diff)
		}
	})

	for _, id := range []string{"0190f2a4-7b1e-7c3d-9a2f-3c4d5e6f7a8b", "no-es-uuid"} {
		t.Run("la venta "+id+" no existe", func(t *testing.T) {
			if _, err := repo.Venta(t.Context(), id); !errors.Is(err, aplicacion.ErrVentaNoExiste) {
				t.Errorf("Venta(%q) = %v, quiere %v", id, err, aplicacion.ErrVentaNoExiste)
			}
		})
	}
}

func TestAnotar(t *testing.T) {
	pool, repo, venta := conVenta(t)
	clave := func(asiento string) string { return "boletos/" + venta + "/" + asiento + ".pdf" }

	if err := repo.Anotar(t.Context(), venta, []aplicacion.Archivo{{Asiento: 3, Clave: clave("3")}}, ahora); err != nil {
		t.Fatalf("Anotar() = %v", err)
	}

	t.Run("el asiento anotado queda generado y el otro no", func(t *testing.T) {
		obtenida, err := repo.Venta(t.Context(), venta)
		if err != nil {
			t.Fatalf("Venta() = %v", err)
		}
		if !obtenida.Asientos[0].Generado || obtenida.Asientos[1].Generado {
			t.Errorf("generados = (%v, %v), quiere (true, false)", obtenida.Asientos[0].Generado, obtenida.Asientos[1].Generado)
		}
	})

	t.Run("avisa que hay boletos nuevos, con sus rutas", func(t *testing.T) {
		quiere := `{"ventaId": "` + venta + `", "boletos": [{"asiento": 3, "clave": "` + clave("3") + `"}]}`
		if n := contar(t, pool, "SELECT count(*) FROM eventos WHERE tipo = 'BoletosGenerados' AND tema = 'ventas' AND grupo = $1 AND datos = $2::jsonb", venta, quiere); n != 1 {
			t.Errorf("avisos con %s = %d, quiere 1", quiere, n)
		}
	})

	t.Run("anotar de nuevo lo mismo no repite el aviso", func(t *testing.T) {
		if err := repo.Anotar(t.Context(), venta, []aplicacion.Archivo{{Asiento: 3, Clave: clave("3")}}, ahora); err != nil {
			t.Fatalf("Anotar() = %v", err)
		}
		if n := contar(t, pool, "SELECT count(*) FROM eventos WHERE tipo = 'BoletosGenerados'"); n != 1 {
			t.Errorf("avisos = %d, quiere 1", n)
		}
	})

	t.Run("el boleto que faltaba sale en otro aviso, solo con él", func(t *testing.T) {
		if err := repo.Anotar(t.Context(), venta, []aplicacion.Archivo{{Asiento: 3, Clave: clave("3")}, {Asiento: 41, Clave: clave("41")}}, ahora); err != nil {
			t.Fatalf("Anotar() = %v", err)
		}
		if n := contar(t, pool, "SELECT count(*) FROM eventos WHERE tipo = 'BoletosGenerados' AND jsonb_array_length(datos->'boletos') = 1"); n != 2 {
			t.Errorf("avisos de un boleto = %d, quiere 2", n)
		}
		if n := contar(t, pool, "SELECT count(*) FROM boletos WHERE venta_id = $1::uuid AND generado_en = $2", venta, ahora); n != 2 {
			t.Errorf("boletos = %d, quiere 2", n)
		}
	})
}
