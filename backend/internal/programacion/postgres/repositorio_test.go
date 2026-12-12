package postgres_test

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/andr2116d/puriy/backend/internal/basedatos/basedatosprueba"
	"github.com/andr2116d/puriy/backend/internal/programacion/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/programacion/dominio"
	"github.com/andr2116d/puriy/backend/internal/programacion/postgres"
)

// baseCargada devuelve la base con los datos iniciales y un reloj fijo en el día anterior a sus
// salidas, que empiezan mañana a las 20:00 de Lima.
func baseCargada(t *testing.T) (*pgxpool.Pool, *postgres.Repositorio, func() time.Time) {
	t.Helper()
	pool := basedatosprueba.Migrada(t).API
	repositorio := postgres.NuevoRepositorio(pool)
	ahora := time.Now
	if _, err := aplicacion.NuevaCargaInicial(repositorio, ahora).Cargar(t.Context(), "admin-1"); err != nil {
		t.Fatalf("Cargar() = %v, quiere nil", err)
	}
	return pool, repositorio, ahora
}

func contar(t *testing.T, pool *pgxpool.Pool, sql string, argumentos ...any) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(t.Context(), sql, argumentos...).Scan(&n); err != nil {
		t.Fatalf("QueryRow(%q) = %v", sql, err)
	}
	return n
}

func idDe(t *testing.T, pool *pgxpool.Pool, sql string, argumentos ...any) int64 {
	t.Helper()
	var id int64
	if err := pool.QueryRow(t.Context(), sql, argumentos...).Scan(&id); err != nil {
		t.Fatalf("QueryRow(%q) = %v", sql, err)
	}
	return id
}

func TestCargarDatosIniciales(t *testing.T) {
	pool, _, _ := baseCargada(t)

	t.Run("deja 50 rutas, 50 buses y una semana de salidas", func(t *testing.T) {
		rutas, buses, salidas := contar(t, pool, "SELECT count(*) FROM rutas"), contar(t, pool, "SELECT count(*) FROM buses"), contar(t, pool, "SELECT count(*) FROM salidas")
		if rutas != 50 || buses != 50 || salidas != 350 {
			t.Errorf("hay %d rutas, %d buses y %d salidas; quiere 50, 50 y 350", rutas, buses, salidas)
		}
	})
}

func TestCargarDatosInicialesALaVez(t *testing.T) {
	pool := basedatosprueba.Migrada(t).API
	repositorio := postgres.NuevoRepositorio(pool)
	var (
		wg         sync.WaitGroup
		mu         sync.Mutex
		resultados []aplicacion.ResumenCarga
	)
	for range 2 {
		wg.Go(func() {
			resumen, err := aplicacion.NuevaCargaInicial(repositorio, time.Now).Cargar(t.Context(), "admin-1")
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				t.Errorf("Cargar() a la vez = %v, quiere nil", err)
			}
			resultados = append(resultados, resumen)
		})
	}
	wg.Wait()

	cargaron := 0
	for _, r := range resultados {
		if !r.YaEstaban {
			cargaron++
		}
	}
	if cargaron != 1 {
		t.Errorf("cargas que escribieron = %d (%+v), quiere 1: la otra espera y encuentra las rutas", cargaron, resultados)
	}
	if n := contar(t, pool, "SELECT count(*) FROM rutas"); n != 50 {
		t.Errorf("hay %d rutas, quiere 50", n)
	}
}

func TestCambiarBus(t *testing.T) {
	pool, repositorio, ahora := baseCargada(t)
	programacion := aplicacion.NuevaProgramacion(repositorio, ahora)
	// La ida Lima - Ica tiene un bus de 52 asientos y su vuelta uno de 36.
	salida := idDe(t, pool, "SELECT s.id FROM salidas s JOIN rutas r ON r.id = s.ruta_id WHERE r.nombre = 'Lima - Ica' ORDER BY s.sale_en LIMIT 1")
	busOriginal := idDe(t, pool, "SELECT bus_id FROM salidas WHERE id = $1", salida)
	bus36 := idDe(t, pool, "SELECT s.bus_id FROM salidas s JOIN rutas r ON r.id = s.ruta_id WHERE r.nombre = 'Ica - Lima' LIMIT 1")
	if _, err := pool.Exec(t.Context(), "INSERT INTO asientos_vendidos (salida_id, asiento, origen, destino) VALUES ($1, 40, 1, 2)", salida); err != nil {
		t.Fatalf("vender el asiento 40: %v", err)
	}

	t.Run("con el asiento 40 vendido no cambia a un bus de 36", func(t *testing.T) {
		err := programacion.CambiarBus(t.Context(), "admin-1", salida, bus36)

		if !errors.Is(err, dominio.ErrFaltanAsientosVendidos) {
			t.Errorf("CambiarBus() = %v, quiere %v", err, dominio.ErrFaltanAsientosVendidos)
		}
		if bus := idDe(t, pool, "SELECT bus_id FROM salidas WHERE id = $1", salida); bus != busOriginal {
			t.Errorf("bus de la salida = %d, quiere el original %d", bus, busOriginal)
		}
	})

	t.Run("no cambia a un bus que esa noche ya sale en otra ruta", func(t *testing.T) {
		busOcupado := idDe(t, pool, "SELECT s.bus_id FROM salidas s JOIN rutas r ON r.id = s.ruta_id WHERE r.nombre = 'Lima - Tumbes' LIMIT 1")

		err := programacion.CambiarBus(t.Context(), "admin-1", salida, busOcupado)
		if !errors.Is(err, dominio.ErrBusOcupado) {
			t.Errorf("CambiarBus() = %v, quiere %v", err, dominio.ErrBusOcupado)
		}
	})

	t.Run("cambia a un bus libre con todos los asientos y registra quién fue", func(t *testing.T) {
		libre := idDe(t, pool, "INSERT INTO buses (placa) VALUES ('LIB-001') RETURNING id")
		if _, err := pool.Exec(t.Context(), "INSERT INTO pisos (bus_id, numero, tipo_asiento) VALUES ($1, 1, 'Semicama'); ", libre); err != nil {
			t.Fatalf("crear el piso: %v", err)
		}
		if _, err := pool.Exec(t.Context(), "INSERT INTO asientos (bus_id, numero, piso, fila, columna) SELECT $1, n, 1, (n + 3) / 4, (n - 1) % 4 + 1 FROM generate_series(1, 44) n", libre); err != nil {
			t.Fatalf("crear los asientos: %v", err)
		}

		if err := programacion.CambiarBus(t.Context(), "admin-1", salida, libre); err != nil {
			t.Fatalf("CambiarBus() = %v, quiere nil", err)
		}
		if n := contar(t, pool, "SELECT count(*) FROM cambios WHERE entidad = 'salida' AND entidad_id = $1 AND accion = 'cambiar_bus' AND hecho_por = 'admin-1'", salida); n != 1 {
			t.Errorf("cambios registrados = %d, quiere 1", n)
		}
	})
}

func TestProgramarRepetidas(t *testing.T) {
	pool := basedatosprueba.Migrada(t).API
	repositorio := postgres.NuevoRepositorio(pool)
	lima := time.FixedZone("Lima", -5*60*60)
	ahora := time.Now().In(lima)
	primera := time.Date(ahora.Year(), ahora.Month(), ahora.Day()+1, 20, 0, 0, 0, lima)
	// El reloj queda medio día antes de la primera salida, así las 90 entran en los 90 días.
	reloj := func() time.Time { return primera.Add(-12 * time.Hour) }
	ruta := idDe(t, pool, `WITH r AS (INSERT INTO rutas (nombre) VALUES ('Lima - Trujillo') RETURNING id),
		t1 AS (INSERT INTO terminales (nombre, ciudad) VALUES ('Terminal Lima', 'Lima') RETURNING id),
		t2 AS (INSERT INTO terminales (nombre, ciudad) VALUES ('Terminal Trujillo', 'Trujillo') RETURNING id),
		p AS (INSERT INTO paradas (ruta_id, orden, terminal_id, minutos_desde_anterior)
			SELECT r.id, 1, t1.id, 0 FROM r, t1 UNION ALL SELECT r.id, 2, t2.id, 540 FROM r, t2)
		SELECT id FROM r`)
	bus := idDe(t, pool, "INSERT INTO buses (placa) VALUES ('ABC-123') RETURNING id")
	programa := aplicacion.Programa{
		RutaID: ruta, BusID: bus, PrimeraSalida: primera, Dias: 90,
		Tarifas: []dominio.Tarifa{{Tramo: dominio.Tramo{Origen: 1, Destino: 2}, TipoAsiento: "Semicama", PrecioCentimos: 5400}},
	}
	dia45 := primera.AddDate(0, 0, 44)
	choque := idDe(t, pool, "INSERT INTO salidas (ruta_id, bus_id, sale_en, llega_en) VALUES ($1, $2, $3, $4) RETURNING id", ruta, bus, dia45.Add(3*time.Hour), dia45.Add(12*time.Hour))

	t.Run("si el día 45 choca con otra salida del bus no crea ninguna de las 90", func(t *testing.T) {
		_, err := aplicacion.NuevaProgramacion(repositorio, reloj).ProgramarRepetidas(t.Context(), "admin-1", programa)

		if !errors.Is(err, dominio.ErrBusOcupado) {
			t.Errorf("ProgramarRepetidas() = %v, quiere %v", err, dominio.ErrBusOcupado)
		}
		if salidas, tarifas, cambios := contar(t, pool, "SELECT count(*) FROM salidas"), contar(t, pool, "SELECT count(*) FROM tarifas"), contar(t, pool, "SELECT count(*) FROM cambios"); salidas != 1 || tarifas != 0 || cambios != 0 {
			t.Errorf("tras el choque hay %d salidas, %d tarifas y %d cambios; quiere solo la que ya estaba", salidas, tarifas, cambios)
		}
	})

	t.Run("sin el choque crea las 90 con sus tarifas", func(t *testing.T) {
		if _, err := pool.Exec(t.Context(), "UPDATE salidas SET cancelada = true WHERE id = $1", choque); err != nil {
			t.Fatalf("cancelar la salida que chocaba: %v", err)
		}

		ids, err := aplicacion.NuevaProgramacion(repositorio, reloj).ProgramarRepetidas(t.Context(), "admin-1", programa)
		if err != nil || len(ids) != 90 {
			t.Fatalf("ProgramarRepetidas() = (%d ids, %v), quiere (90, nil)", len(ids), err)
		}
		if tarifas := contar(t, pool, "SELECT count(*) FROM tarifas"); tarifas != 90 {
			t.Errorf("tarifas = %d, quiere 90", tarifas)
		}
		var llegaEn time.Time
		if err := pool.QueryRow(t.Context(), "SELECT llega_en FROM salidas WHERE id = $1", ids[89]).Scan(&llegaEn); err != nil || !llegaEn.Equal(primera.AddDate(0, 0, 89).Add(9*time.Hour)) {
			t.Errorf("llegada de la última = (%v, %v), quiere %v", llegaEn, err, primera.AddDate(0, 0, 89).Add(9*time.Hour))
		}
	})
}

func TestCancelarConVentas(t *testing.T) {
	pool, repositorio, ahora := baseCargada(t)
	salida := idDe(t, pool, "SELECT id FROM salidas ORDER BY sale_en, id LIMIT 1")
	if _, err := pool.Exec(t.Context(), "INSERT INTO asientos_vendidos (salida_id, asiento, origen, destino) VALUES ($1, 12, 1, 2)", salida); err != nil {
		t.Fatalf("vender el asiento 12: %v", err)
	}
	programacion := aplicacion.NuevaProgramacion(repositorio, ahora)

	for range 2 {
		if err := programacion.Cancelar(t.Context(), "admin-1", salida); err != nil {
			t.Fatalf("Cancelar() = %v, quiere nil", err)
		}
	}

	var tema, tipo, grupo string
	var datos map[string]any
	if err := pool.QueryRow(t.Context(), "SELECT tema, tipo, grupo, datos FROM eventos").Scan(&tema, &tipo, &grupo, &datos); err != nil {
		t.Fatalf("leer el evento: %v (quiere uno solo aunque se canceló dos veces)", err)
	}
	if tema != "salidas" || tipo != "SalidaModificada" || grupo != strconv.FormatInt(salida, 10) {
		t.Errorf("evento = %s/%s del grupo %s, quiere salidas/SalidaModificada del grupo %d", tema, tipo, grupo, salida)
	}
	if datos["salidaId"] != float64(salida) || datos["motivo"] != "cancelada" {
		evento, _ := json.Marshal(datos)
		t.Errorf("datos = %s, quiere la salida %d cancelada", evento, salida)
	}
}

func TestCambiarTerminal(t *testing.T) {
	pool, repositorio, ahora := baseCargada(t)
	salida := idDe(t, pool, "SELECT s.id FROM salidas s JOIN rutas r ON r.id = s.ruta_id WHERE r.nombre = 'Lima - Tumbes' ORDER BY s.sale_en LIMIT 1")
	norte := idDe(t, pool, "SELECT id FROM terminales WHERE nombre = 'Terminal Lima Norte'")
	trujillo := idDe(t, pool, "SELECT id FROM terminales WHERE nombre = 'Terminal Trujillo'")
	if _, err := pool.Exec(t.Context(), "INSERT INTO asientos_vendidos (salida_id, asiento, origen, destino) VALUES ($1, 12, 1, 2)", salida); err != nil {
		t.Fatalf("vender el asiento 12: %v", err)
	}
	programacion := aplicacion.NuevaProgramacion(repositorio, ahora)

	if err := programacion.CambiarTerminal(t.Context(), "admin-1", salida, 1, norte); err != nil {
		t.Fatalf("CambiarTerminal(a Lima Norte) = %v, quiere nil", err)
	}

	var usada int64
	if err := pool.QueryRow(t.Context(), "SELECT terminal_id FROM terminales_de_salida WHERE salida_id = $1 AND orden = 1", salida).Scan(&usada); err != nil || usada != norte {
		t.Errorf("terminal de la parada 1 = (%d, %v), quiere %d", usada, err, norte)
	}
	var datos map[string]any
	if err := pool.QueryRow(t.Context(), "SELECT datos FROM eventos").Scan(&datos); err != nil {
		t.Fatalf("leer el evento: %v", err)
	}
	if datos["motivo"] != "cambio_de_terminal" || datos["parada"] != float64(1) || datos["terminal"] != "Terminal Lima Norte" {
		evento, _ := json.Marshal(datos)
		t.Errorf("datos = %s, quiere el cambio a Terminal Lima Norte en la parada 1", evento)
	}
	var hechoPor string
	if err := pool.QueryRow(t.Context(), "SELECT hecho_por FROM cambios WHERE accion = 'cambiar_terminal' AND entidad_id = $1", salida).Scan(&hechoPor); err != nil || hechoPor != "admin-1" {
		t.Errorf("cambio registrado por (%q, %v), quiere admin-1", hechoPor, err)
	}

	// La parada 1 ahora está en Lima Norte, y Trujillo sigue siendo otra ciudad.
	if err := programacion.CambiarTerminal(t.Context(), "admin-1", salida, 1, trujillo); !errors.Is(err, dominio.ErrOtraCiudad) {
		t.Errorf("CambiarTerminal(a Trujillo) = %v, quiere %v", err, dominio.ErrOtraCiudad)
	}
	if err := programacion.CambiarTerminal(t.Context(), "admin-1", salida, 9, norte); !errors.Is(err, dominio.ErrNoExiste) {
		t.Errorf("CambiarTerminal(parada 9) = %v, quiere %v", err, dominio.ErrNoExiste)
	}
}

func TestPrecioDeTramo(t *testing.T) {
	pool, repositorio, _ := baseCargada(t)
	salida := idDe(t, pool, "SELECT s.id FROM salidas s JOIN rutas r ON r.id = s.ruta_id WHERE r.nombre = 'Lima - Tumbes' LIMIT 1")
	consulta := aplicacion.NuevaConsulta(repositorio)

	// Trujillo es la parada 2 y Chiclayo la 3: son 240 minutos a 18 céntimos en Cama 160°.
	precio, err := consulta.PrecioDeTramo(t.Context(), salida, dominio.Tramo{Origen: 2, Destino: 3}, "Cama 160°")
	if err != nil || precio != 4300 {
		t.Errorf("PrecioDeTramo(Trujillo-Chiclayo) = (%d, %v), quiere (4300, nil)", precio, err)
	}
	todaLaRuta, err := consulta.PrecioDeTramo(t.Context(), salida, dominio.Tramo{Origen: 1, Destino: 5}, "Cama 160°")
	if err != nil || todaLaRuta == precio {
		t.Errorf("PrecioDeTramo(Lima-Tumbes) = (%d, %v), quiere un precio distinto al del tramo", todaLaRuta, err)
	}
	if _, err := consulta.PrecioDeTramo(t.Context(), 999999, dominio.Tramo{Origen: 2, Destino: 3}, "Cama 160°"); !errors.Is(err, dominio.ErrNoExiste) {
		t.Errorf("PrecioDeTramo(salida inexistente) = %v, quiere %v", err, dominio.ErrNoExiste)
	}
}

func TestSalidas(t *testing.T) {
	_, repositorio, _ := baseCargada(t)

	salidas, err := aplicacion.NuevaConsulta(repositorio).Salidas(t.Context(), 50)
	if err != nil || len(salidas) != 50 {
		t.Fatalf("Salidas(50) = (%d, %v), quiere (50, nil)", len(salidas), err)
	}
	for i := 1; i < len(salidas); i++ {
		if salidas[i].SaleEn.Before(salidas[i-1].SaleEn) {
			t.Fatalf("Salidas() no está en orden de salida: %v antes que %v", salidas[i-1].SaleEn, salidas[i].SaleEn)
		}
	}
	if salidas[0].Ruta == "" || salidas[0].Placa == "" {
		t.Errorf("primera salida = %+v, quiere con ruta y placa", salidas[0])
	}
}

type firmadorFalso struct{}

func (firmadorFalso) FirmarSubida(_ context.Context, clave, _ string) (string, error) {
	return "https://medios.example/" + clave, nil
}

func TestPedirSubida(t *testing.T) {
	pool, repositorio, _ := baseCargada(t)
	bus := idDe(t, pool, "SELECT id FROM buses ORDER BY id LIMIT 1")
	fotos := aplicacion.NuevasFotos(repositorio, firmadorFalso{}, func() string { return "frente" })

	subida, err := fotos.PedirSubida(t.Context(), "admin-1", bus, "image/jpeg")
	if err != nil {
		t.Fatalf("PedirSubida() = %v, quiere nil", err)
	}
	var registrada int64
	if err := pool.QueryRow(t.Context(), "SELECT bus_id FROM fotos_bus WHERE clave = $1", subida.Clave).Scan(&registrada); err != nil || registrada != bus {
		t.Errorf("foto registrada del bus (%d, %v), quiere %d", registrada, err, bus)
	}
	if _, err := fotos.PedirSubida(t.Context(), "admin-1", 999999, "image/jpeg"); !errors.Is(err, dominio.ErrNoExiste) {
		t.Errorf("PedirSubida(bus inexistente) = %v, quiere %v", err, dominio.ErrNoExiste)
	}
	if diff := cmp.Diff("originales/buses/"+strconv.FormatInt(bus, 10)+"/frente.jpg", subida.Clave); diff != "" {
		t.Errorf("clave (-quiere +obtenido):\n%s", diff)
	}
}

func TestGuardarRuta(t *testing.T) {
	t.Run("una parada en una terminal que no existe hace fallar la ruta entera", func(t *testing.T) {
		pool := basedatosprueba.Migrada(t).API
		repositorio := postgres.NuevoRepositorio(pool)
		ruta := dominio.Ruta{Nombre: "Lima - Nadie", Paradas: []dominio.Parada{
			{Terminal: "Terminal que no existe"},
			{Terminal: "Otra que tampoco", MinutosDesdeAnterior: 60},
		}}

		err := repositorio.EnTransaccionDeCarga(t.Context(), func(tx aplicacion.TransaccionDeCarga) error {
			_, err := tx.GuardarRuta(t.Context(), ruta)
			return err
		})

		if !errors.Is(err, dominio.ErrNoExiste) {
			t.Errorf("GuardarRuta() con terminales que no existen = %v, quiere ErrNoExiste", err)
		}
		if rutas := contar(t, pool, "SELECT count(*) FROM rutas"); rutas != 0 {
			t.Errorf("quedaron %d rutas, quiere 0: una ruta sin sus paradas no debe guardarse", rutas)
		}
	})
}

func TestGuardarTerminal(t *testing.T) {
	pool := basedatosprueba.Migrada(t).API
	repositorio := postgres.NuevoRepositorio(pool)
	piura := dominio.Terminal{Nombre: "Terminal Piura", Ciudad: "Piura", Direccion: "Av. Sánchez Cerro 1234", Referencia: "Frente al óvalo"}

	err := repositorio.EnTransaccionDeCarga(t.Context(), func(tx aplicacion.TransaccionDeCarga) error {
		return tx.GuardarTerminal(t.Context(), piura)
	})
	if err != nil {
		t.Fatalf("GuardarTerminal() = %v, quiere nil", err)
	}

	var leida dominio.Terminal
	err = pool.QueryRow(t.Context(), "SELECT nombre, ciudad, direccion, referencia FROM terminales").Scan(&leida.Nombre, &leida.Ciudad, &leida.Direccion, &leida.Referencia)
	if err != nil {
		t.Fatalf("leer la terminal = %v", err)
	}
	if diff := cmp.Diff(piura, leida); diff != "" {
		t.Errorf("terminal guardada (-quiere +tiene):\n%s", diff)
	}
}

func TestGuardarTerminalQueYaExiste(t *testing.T) {
	pool := basedatosprueba.Migrada(t).API
	repositorio := postgres.NuevoRepositorio(pool)
	ejecutar := func(sql string, argumentos ...any) {
		t.Helper()
		if _, err := pool.Exec(t.Context(), sql, argumentos...); err != nil {
			t.Fatalf("%s = %v", sql, err)
		}
	}
	// Terminales cargadas antes de que existieran la dirección y la referencia, y una ya completada.
	ejecutar("INSERT INTO terminales (nombre, ciudad) VALUES ('Terminal Piura', 'Piura')")
	ejecutar("INSERT INTO terminales (nombre, ciudad, direccion, referencia) VALUES ('Terminal Tumbes', 'Tumbes', 'Av. Tumbes 1', 'La real')")

	err := repositorio.EnTransaccionDeCarga(t.Context(), func(tx aplicacion.TransaccionDeCarga) error {
		for _, terminal := range []dominio.Terminal{
			{Nombre: "Terminal Piura", Ciudad: "Piura", Direccion: "Av. de los Viajeros 100", Referencia: "Dirección de ejemplo"},
			{Nombre: "Terminal Tumbes", Ciudad: "Tumbes", Direccion: "Av. de los Viajeros 110", Referencia: "Dirección de ejemplo"},
		} {
			if err := tx.GuardarTerminal(t.Context(), terminal); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("GuardarTerminal() = %v, quiere nil", err)
	}

	filas, err := pool.Query(t.Context(), "SELECT nombre, ciudad, direccion, referencia FROM terminales ORDER BY nombre")
	if err != nil {
		t.Fatalf("leer las terminales = %v", err)
	}
	leidas, err := pgx.CollectRows(filas, pgx.RowToStructByNameLax[dominio.Terminal])
	if err != nil {
		t.Fatalf("leer las terminales = %v", err)
	}
	quiere := []dominio.Terminal{
		{Nombre: "Terminal Piura", Ciudad: "Piura", Direccion: "Av. de los Viajeros 100", Referencia: "Dirección de ejemplo"},
		{Nombre: "Terminal Tumbes", Ciudad: "Tumbes", Direccion: "Av. Tumbes 1", Referencia: "La real"},
	}
	if diff := cmp.Diff(quiere, leidas); diff != "" {
		t.Errorf("terminales (-quiere +tiene), la vacía se completa y la escrita no se toca:\n%s", diff)
	}
}
