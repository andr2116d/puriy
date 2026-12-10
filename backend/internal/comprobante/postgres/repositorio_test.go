package postgres_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/andr2116d/puriy/backend/internal/basedatos/basedatosprueba"
	"github.com/andr2116d/puriy/backend/internal/comprobante/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/comprobante/postgres"
)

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
	_, repo, ventas := conVentas(t, 1)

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

	t.Run("una venta que no existe", func(t *testing.T) {
		for _, id := range []string{"0190a1b2-0000-7000-8000-000000000009", "no-es-uuid"} {
			if _, err := repo.Venta(t.Context(), id); !errors.Is(err, aplicacion.ErrVentaNoExiste) {
				t.Errorf("Venta(%q) = %v, quiere ErrVentaNoExiste", id, err)
			}
		}
	})
}
