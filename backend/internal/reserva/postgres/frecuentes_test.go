package postgres_test

import (
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/andr2116d/puriy/backend/internal/reserva/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
	"github.com/andr2116d/puriy/backend/internal/reserva/postgres"
)

var _ aplicacion.LectorDeFrecuentes = (*postgres.Repositorio)(nil)

func TestPasajerosFrecuentes(t *testing.T) {
	pool, repositorio, salida := conSalida(t)
	cuenta := dominio.TitularDeCuenta("cuenta-ana")
	// Cada venta lleva a una persona; la huella dice quién es y los datos, cómo se escribió.
	vender := func(asiento int, titular, persona, datos, cuando string) string {
		t.Helper()
		venta := conVenta(t, pool, repositorio, salida, "v"+datos, asiento, "chr_1")
		aNombreDe(t, pool, venta, titular)
		ejecutarEn(t, pool, "UPDATE ventas SET creado_en = $2 WHERE id = $1", venta, cuando)
		// En la misma salida una persona no repite asiento, así que se reparte en tramos que no se cruzan.
		ejecutarEn(t, pool, "UPDATE asientos_vendidos SET origen = $2, destino = $3, huella = $4, datos = $5 WHERE venta_id = $1",
			venta, asiento, asiento+1, []byte(persona), []byte(datos))
		return venta
	}
	vender(1, cuenta, "beto", "beto viejo", "2026-01-01")
	vender(2, cuenta, "beto", "beto nuevo", "2026-05-01")
	vender(3, cuenta, "caro", "caro", "2026-03-01")
	vender(4, cuenta, "dani", "dani", "2026-04-01")
	vender(5, dominio.TitularDeCuenta("cuenta-otra"), "eva", "eva", "2026-06-01")
	anulada := vender(6, cuenta, "fito", "fito", "2026-07-01")
	if _, err := repositorio.Anular(t.Context(), anulada, "no viaja", "supervisor-1", ahora); err != nil {
		t.Fatalf("Anular() = %v", err)
	}

	leer := func(t *testing.T, limite int) (leidos []string) {
		t.Helper()
		datos, err := repositorio.PasajerosFrecuentes(t.Context(), cuenta, limite)
		if err != nil {
			t.Fatalf("PasajerosFrecuentes() = %v", err)
		}
		for _, d := range datos {
			leidos = append(leidos, string(d))
		}
		return leidos
	}

	t.Run("una vez cada persona, la que más viaja primero y luego la más reciente, con sus últimos datos", func(t *testing.T) {
		if leidos := leer(t, 8); !slices.Equal(leidos, []string{"beto nuevo", "dani", "caro"}) {
			t.Errorf("frecuentes = %q, quiere beto nuevo, dani y caro: ni ajenos ni de ventas anuladas", leidos)
		}
	})

	t.Run("solo los que se piden", func(t *testing.T) {
		if leidos := leer(t, 1); !slices.Equal(leidos, []string{"beto nuevo"}) {
			t.Errorf("frecuentes = %q, quiere solo beto nuevo", leidos)
		}
	})
}

func ejecutarEn(t *testing.T, pool *pgxpool.Pool, sql string, argumentos ...any) {
	t.Helper()
	if _, err := pool.Exec(t.Context(), sql, argumentos...); err != nil {
		t.Fatalf("Exec(%q) = %v", sql, err)
	}
}
