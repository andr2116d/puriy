package postgres_test

import (
	"slices"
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
	n := norte{pool: pool, ruta: ruta, norte: limaNorte}
	n.bus = n.nuevoBus(t, "PRY-001")
	return n
}

func (n norte) nuevoBus(t *testing.T, placa string) int64 {
	t.Helper()
	bus := idDe(t, n.pool, "INSERT INTO buses (placa) VALUES ($1) RETURNING id", placa)
	ejecutar(t, n.pool, "INSERT INTO pisos (bus_id, numero, tipo_asiento) VALUES ($1, 1, 'Cama 160°'), ($1, 2, 'Cama 140°')", bus)
	ejecutar(t, n.pool, `
		INSERT INTO asientos (bus_id, numero, piso, fila, columna)
		SELECT $1, n, CASE WHEN n <= 12 THEN 1 ELSE 2 END, (n - 1) % 12 / 3 + 1, (n - 1) % 3 + 1
		FROM generate_series(1, 16) n`, bus)
	return bus
}

// salida programa la ruta con la tarifa de toda la ruta y la del tramo Trujillo - Chiclayo.
func (n norte) salida(t *testing.T, saleEn time.Time) int64 {
	t.Helper()
	return n.salidaEnBus(t, n.bus, saleEn)
}

func (n norte) salidaEnBus(t *testing.T, bus int64, saleEn time.Time) int64 {
	t.Helper()
	id := idDe(t, n.pool, "INSERT INTO salidas (ruta_id, bus_id, sale_en, llega_en) VALUES ($1, $2, $3, $4) RETURNING id",
		n.ruta, bus, saleEn, saleEn.Add(1290*time.Minute))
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

func TestViajesConLaCiudadEnOtrasMayusculas(t *testing.T) {
	ruta := rutaDelNorte(t)
	salida := ruta.salida(t, enLima(t, "2026-12-10 20:00"))
	repositorio := postgres.NuevoRepositorio(ruta.pool)

	if salidas := salidasDe(t, repositorio, "trujillo", "CHICLAYO", "2026-12-11"); !slices.Equal(salidas, []int64{salida}) {
		t.Errorf("salidas de trujillo a CHICLAYO = %v, quiere [%d]", salidas, salida)
	}
}

func salidasDe(t *testing.T, repositorio *postgres.Repositorio, origen, destino, dia string) []int64 {
	t.Helper()
	desde := enLima(t, dia+" 00:00")
	viajes, err := repositorio.Viajes(t.Context(), origen, destino, desde, desde.AddDate(0, 0, 1))
	if err != nil {
		t.Fatalf("Viajes(%s, %s, %s) = %v", origen, destino, dia, err)
	}
	var ids []int64
	for _, v := range viajes {
		ids = append(ids, v.SalidaID)
	}
	return ids
}

func TestViajesQueNoSeOfrecen(t *testing.T) {
	ruta := rutaDelNorte(t)
	repositorio := postgres.NuevoRepositorio(ruta.pool)
	salida := ruta.salida(t, enLima(t, "2026-12-10 20:00"))

	t.Run("en sentido contrario", func(t *testing.T) {
		if ids := salidasDe(t, repositorio, "Chiclayo", "Trujillo", "2026-12-11"); len(ids) != 0 {
			t.Errorf("Viajes(Chiclayo, Trujillo) = %v, quiere ninguno", ids)
		}
	})

	t.Run("el día en que la ruta sale de Lima y no pasa por Trujillo", func(t *testing.T) {
		if ids := salidasDe(t, repositorio, "Trujillo", "Chiclayo", "2026-12-10"); len(ids) != 0 {
			t.Errorf("Viajes(Trujillo, Chiclayo, 10 de diciembre) = %v, quiere ninguno", ids)
		}
	})

	t.Run("un tramo sin tarifa", func(t *testing.T) {
		if ids := salidasDe(t, repositorio, "Trujillo", "Piura", "2026-12-11"); len(ids) != 0 {
			t.Errorf("Viajes(Trujillo, Piura) = %v, quiere ninguno", ids)
		}
	})

	t.Run("una salida cancelada", func(t *testing.T) {
		ejecutar(t, ruta.pool, "UPDATE salidas SET cancelada = true WHERE id = $1", salida)

		if ids := salidasDe(t, repositorio, "Trujillo", "Chiclayo", "2026-12-11"); len(ids) != 0 {
			t.Errorf("Viajes() con la salida cancelada = %v, quiere ninguno", ids)
		}
	})
}

func TestViajesDeVariasSalidas(t *testing.T) {
	ruta := rutaDelNorte(t)
	repositorio := postgres.NuevoRepositorio(ruta.pool)
	segunda := ruta.salida(t, enLima(t, "2026-12-12 20:00"))
	primera := ruta.salida(t, enLima(t, "2026-12-11 20:00"))

	t.Run("cada día trae solo las salidas que pasan ese día por el origen", func(t *testing.T) {
		if diff := cmp.Diff([]int64{primera}, salidasDe(t, repositorio, "Lima", "Tumbes", "2026-12-11")); diff != "" {
			t.Errorf("Viajes(Lima, Tumbes, 11 de diciembre) (-quiere +obtenido):\n%s", diff)
		}
		if diff := cmp.Diff([]int64{segunda}, salidasDe(t, repositorio, "Lima", "Tumbes", "2026-12-12")); diff != "" {
			t.Errorf("Viajes(Lima, Tumbes, 12 de diciembre) (-quiere +obtenido):\n%s", diff)
		}
	})

	t.Run("ordenadas por la hora en el origen", func(t *testing.T) {
		tercera := ruta.salidaEnBus(t, ruta.nuevoBus(t, "PRY-002"), enLima(t, "2026-12-11 08:00"))

		if diff := cmp.Diff([]int64{tercera, primera}, salidasDe(t, repositorio, "Lima", "Tumbes", "2026-12-11")); diff != "" {
			t.Errorf("Viajes(Lima, Tumbes) (-quiere +obtenido):\n%s", diff)
		}
	})
}

func TestViajesAsientosLibres(t *testing.T) {
	ruta := rutaDelNorte(t)
	repositorio := postgres.NuevoRepositorio(ruta.pool)
	salida := ruta.salida(t, enLima(t, "2026-12-10 20:00"))
	vender := func(asiento, origen, destino int) {
		ejecutar(t, ruta.pool, "INSERT INTO asientos_vendidos (salida_id, asiento, origen, destino) VALUES ($1, $2, $3, $4)",
			salida, asiento, origen, destino)
	}
	vender(1, 1, 2) // Lima - Trujillo: termina donde empieza el tramo.
	vender(2, 3, 5) // Chiclayo - Tumbes: empieza donde termina el tramo.
	vender(3, 1, 5) // toda la ruta.
	vender(4, 2, 3) // el mismo tramo.
	vender(5, 1, 3) // Lima - Chiclayo: se cruza.
	vender(5, 4, 5) // el mismo asiento, vendido otra vez más adelante.

	desde := enLima(t, "2026-12-11 00:00")
	viajes, err := repositorio.Viajes(t.Context(), "Trujillo", "Chiclayo", desde, desde.AddDate(0, 0, 1))
	if err != nil || len(viajes) != 1 {
		t.Fatalf("Viajes() = %v, %v; quiere un viaje", viajes, err)
	}

	if libres := viajes[0].AsientosLibres; libres != 13 {
		t.Errorf("AsientosLibres = %d, quiere 13: solo los asientos 3, 4 y 5 se cruzan con el tramo", libres)
	}
}

func TestViajesSinLosAsientosApartados(t *testing.T) {
	ruta := rutaDelNorte(t)
	repositorio := postgres.NuevoRepositorio(ruta.pool)
	salida := ruta.salida(t, enLima(t, "2026-12-10 20:00"))
	apartar(t, ruta, salida, 1, 1, 5, 10*time.Minute) // toda la ruta, con la compra en curso.
	apartar(t, ruta, salida, 2, 1, 5, -time.Minute)   // la compra ya venció.
	apartar(t, ruta, salida, 3, 3, 5, 10*time.Minute) // Chiclayo - Tumbes: no se cruza.
	vender(t, ruta, salida, 4, 1, 3)
	apartar(t, ruta, salida, 4, 3, 5, 10*time.Minute) // vendido antes y apartado después: cuenta una vez.

	desde := enLima(t, "2026-12-11 00:00")
	viajes, err := repositorio.Viajes(t.Context(), "Trujillo", "Chiclayo", desde, desde.AddDate(0, 0, 1))
	if err != nil || len(viajes) != 1 {
		t.Fatalf("Viajes() = %v, %v; quiere un viaje", viajes, err)
	}

	if libres := viajes[0].AsientosLibres; libres != 14 {
		t.Errorf("AsientosLibres = %d, quiere 14: solo el asiento apartado 1 y el vendido 4 se cruzan con el tramo", libres)
	}
}

func TestViajesConOtraTerminal(t *testing.T) {
	ruta := rutaDelNorte(t)
	repositorio := postgres.NuevoRepositorio(ruta.pool)
	salida := ruta.salida(t, enLima(t, "2026-12-11 20:00"))
	ejecutar(t, ruta.pool, "INSERT INTO terminales_de_salida (salida_id, orden, terminal_id) VALUES ($1, 1, $2)", salida, ruta.norte)

	desde := enLima(t, "2026-12-11 00:00")
	viajes, err := repositorio.Viajes(t.Context(), "Lima", "Tumbes", desde, desde.AddDate(0, 0, 1))
	if err != nil || len(viajes) != 1 {
		t.Fatalf("Viajes() = %v, %v; quiere un viaje", viajes, err)
	}

	if terminal := viajes[0].Sube.Terminal; terminal != "Terminal Lima Norte" {
		t.Errorf("Sube.Terminal = %q, quiere la terminal que usa la salida, Terminal Lima Norte", terminal)
	}
}

func TestCiudades(t *testing.T) {
	ruta := rutaDelNorte(t)
	ejecutar(t, ruta.pool, "INSERT INTO terminales (nombre, ciudad) VALUES ('Terminal Huánuco', 'Huánuco')")

	ciudades, err := postgres.NuevoRepositorio(ruta.pool).Ciudades(t.Context())
	if err != nil {
		t.Fatalf("Ciudades() = %v", err)
	}

	quiere := []string{"Chiclayo", "Huánuco", "Lima", "Piura", "Trujillo", "Tumbes"}
	if diff := cmp.Diff(quiere, ciudades); diff != "" {
		t.Errorf("Ciudades() (-quiere +obtenido), una vez cada una aunque tenga dos terminales:\n%s", diff)
	}
}

func tramosDe(viajes []dominio.Viaje) []string {
	var tramos []string
	for _, v := range viajes {
		tramos = append(tramos, v.Sube.Ciudad+"-"+v.Baja.Ciudad)
	}
	return tramos
}

func TestViajesHaciaCualquierCiudad(t *testing.T) {
	ruta := rutaDelNorte(t)
	repositorio := postgres.NuevoRepositorio(ruta.pool)
	ruta.salida(t, enLima(t, "2026-12-10 20:00"))
	dia := func(texto string) (time.Time, time.Time) {
		desde := enLima(t, texto+" 00:00")
		return desde, desde.AddDate(0, 0, 1)
	}

	t.Run("desde un origen trae cada destino con tarifa", func(t *testing.T) {
		desde, hasta := dia("2026-12-10")
		viajes, err := repositorio.ViajesDesde(t.Context(), "Lima", desde, hasta)
		if err != nil {
			t.Fatalf("ViajesDesde() = %v", err)
		}
		if diff := cmp.Diff([]string{"Lima-Tumbes"}, tramosDe(viajes)); diff != "" {
			t.Errorf("ViajesDesde(Lima) (-quiere +obtenido):\n%s", diff)
		}
	})

	t.Run("hacia un destino trae cada origen con tarifa", func(t *testing.T) {
		desde, hasta := dia("2026-12-11")
		viajes, err := repositorio.ViajesHacia(t.Context(), "Chiclayo", desde, hasta)
		if err != nil {
			t.Fatalf("ViajesHacia() = %v", err)
		}
		if diff := cmp.Diff([]string{"Trujillo-Chiclayo"}, tramosDe(viajes)); diff != "" {
			t.Errorf("ViajesHacia(Chiclayo) (-quiere +obtenido):\n%s", diff)
		}
	})
}
