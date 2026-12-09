package postgres_test

import (
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/andr2116d/puriy/backend/internal/basedatos/basedatosprueba"
	"github.com/andr2116d/puriy/backend/internal/busqueda/dominio"
	"github.com/andr2116d/puriy/backend/internal/busqueda/postgres"
)

func enLima(t *testing.T, texto string) time.Time {
	t.Helper()
	instante, err := time.ParseInLocation("2006-01-02 15:04", texto, dominio.ZonaLima())
	if err != nil {
		t.Fatalf("leer la hora %q: %v", texto, err)
	}
	return instante
}

func ejecutar(t *testing.T, pool *pgxpool.Pool, sql string, argumentos ...any) {
	t.Helper()
	if _, err := pool.Exec(t.Context(), sql, argumentos...); err != nil {
		t.Fatalf("Exec(%q) = %v", sql, err)
	}
}

func idDe(t *testing.T, pool *pgxpool.Pool, sql string, argumentos ...any) int64 {
	t.Helper()
	var id int64
	if err := pool.QueryRow(t.Context(), sql, argumentos...).Scan(&id); err != nil {
		t.Fatalf("QueryRow(%q) = %v", sql, err)
	}
	return id
}

// norte arma la ruta Lima - Trujillo - Chiclayo - Piura - Tumbes con un bus de dos pisos: 12 camas
// de 160° abajo y 4 de 140° arriba.
type norte struct {
	pool  *pgxpool.Pool
	ruta  int64
	bus   int64
	norte int64
}

func rutaDelNorte(t *testing.T) norte {
	t.Helper()
	pool := basedatosprueba.Migrada(t).API
	for _, ciudad := range []string{"Lima", "Trujillo", "Chiclayo", "Piura", "Tumbes"} {
		ejecutar(t, pool, "INSERT INTO terminales (nombre, ciudad) VALUES ($1, $2)", "Terminal "+ciudad, ciudad)
	}
	limaNorte := idDe(t, pool, "INSERT INTO terminales (nombre, ciudad) VALUES ('Terminal Lima Norte', 'Lima') RETURNING id")
	ruta := idDe(t, pool, "INSERT INTO rutas (nombre) VALUES ('Lima - Tumbes') RETURNING id")
	paradas := []struct {
		ciudad  string
		minutos int
	}{{"Lima", 0}, {"Trujillo", 540}, {"Chiclayo", 240}, {"Piura", 210}, {"Tumbes", 300}}
	for i, p := range paradas {
		ejecutar(t, pool, `
			INSERT INTO paradas (ruta_id, orden, terminal_id, minutos_desde_anterior)
			SELECT $1, $2, id, $3 FROM terminales WHERE nombre = $4`, ruta, i+1, p.minutos, "Terminal "+p.ciudad)
	}
	bus := idDe(t, pool, "INSERT INTO buses (placa) VALUES ('PRY-001') RETURNING id")
	ejecutar(t, pool, "INSERT INTO pisos (bus_id, numero, tipo_asiento) VALUES ($1, 1, 'Cama 160°'), ($1, 2, 'Cama 140°')", bus)
	ejecutar(t, pool, `
		INSERT INTO asientos (bus_id, numero, piso, fila, columna)
		SELECT $1, n, CASE WHEN n <= 12 THEN 1 ELSE 2 END, (n - 1) % 12 / 3 + 1, (n - 1) % 3 + 1
		FROM generate_series(1, 16) n`, bus)
	return norte{pool: pool, ruta: ruta, bus: bus, norte: limaNorte}
}

// salida programa la ruta con la tarifa de toda la ruta y la del tramo Trujillo - Chiclayo.
func (n norte) salida(t *testing.T, saleEn time.Time) int64 {
	t.Helper()
	id := idDe(t, n.pool, "INSERT INTO salidas (ruta_id, bus_id, sale_en, llega_en) VALUES ($1, $2, $3, $4) RETURNING id",
		n.ruta, n.bus, saleEn, saleEn.Add(1290*time.Minute))
	ejecutar(t, n.pool, `
		INSERT INTO tarifas (salida_id, origen, destino, tipo_asiento, precio_centimos) VALUES
			($1, 1, 5, 'Cama 160°', 23200), ($1, 1, 5, 'Cama 140°', 18100),
			($1, 2, 3, 'Cama 160°', 4300), ($1, 2, 3, 'Cama 140°', 3400)`, id)
	return id
}

func TestViajesPorTramoIntermedio(t *testing.T) {
	ruta := rutaDelNorte(t)
	salida := ruta.salida(t, enLima(t, "2026-12-10 20:00"))
	repositorio := postgres.NuevoRepositorio(ruta.pool)

	viajes, err := repositorio.Viajes(t.Context(), "Trujillo", "Chiclayo", enLima(t, "2026-12-11 00:00"), enLima(t, "2026-12-12 00:00"))
	if err != nil {
		t.Fatalf("Viajes() = %v", err)
	}

	quiere := []dominio.Viaje{{
		SalidaID: salida,
		Sube:     dominio.Parada{Orden: 2, Ciudad: "Trujillo", Terminal: "Terminal Trujillo", Hora: enLima(t, "2026-12-11 05:00")},
		Baja:     dominio.Parada{Orden: 3, Ciudad: "Chiclayo", Terminal: "Terminal Chiclayo", Hora: enLima(t, "2026-12-11 09:00")},
		Servicios: []dominio.Servicio{
			{TipoAsiento: "Cama 140°", PrecioCentimos: 3400},
			{TipoAsiento: "Cama 160°", PrecioCentimos: 4300},
		},
		AsientosLibres: 16,
	}}
	if diff := cmp.Diff(quiere, viajes, cmp.Comparer(time.Time.Equal)); diff != "" {
		t.Errorf("Viajes(Trujillo, Chiclayo) (-quiere +obtenido):\n%s", diff)
	}
}
