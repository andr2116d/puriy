package migraciones_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/andr2116d/puriy/backend/internal/basedatos/basedatosprueba"
)

const (
	codigoRepetido       = "23505"
	codigoRestriccion    = "23514"
	codigoSinReferencia  = "23503"
	codigoExclusion      = "23P01"
	codigoSinPrivilegios = "42501"
)

func TestTerminales(t *testing.T) {
	pool := basedatosprueba.Migrada(t).API

	t.Run("no repite el nombre", func(t *testing.T) {
		ejecutarSinError(t, pool, "INSERT INTO terminales (nombre, ciudad) VALUES ('Terminal Trujillo', 'Trujillo')")

		err := ejecutar(t, pool, "INSERT INTO terminales (nombre, ciudad) VALUES ('Terminal Trujillo', 'Trujillo')")
		quiereCodigo(t, err, codigoRepetido)
	})

	t.Run("no acepta un nombre vacío", func(t *testing.T) {
		err := ejecutar(t, pool, "INSERT INTO terminales (nombre, ciudad) VALUES ('', 'Piura')")
		quiereCodigo(t, err, codigoRestriccion)
	})

	t.Run("guarda la dirección y la referencia para el pasajero", func(t *testing.T) {
		ejecutarSinError(t, pool, "INSERT INTO terminales (nombre, ciudad, direccion, referencia) VALUES ('Terminal Piura', 'Piura', 'Av. Sánchez Cerro 1234', 'Frente al óvalo')")

		var direccion, referencia string
		err := pool.QueryRow(t.Context(), "SELECT direccion, referencia FROM terminales WHERE nombre = 'Terminal Piura'").Scan(&direccion, &referencia)
		if err != nil || direccion != "Av. Sánchez Cerro 1234" || referencia != "Frente al óvalo" {
			t.Fatalf("leído %q, %q, %v", direccion, referencia, err)
		}
	})

	t.Run("una terminal sin dirección queda con la dirección vacía", func(t *testing.T) {
		var direccion, referencia string
		err := pool.QueryRow(t.Context(), "SELECT direccion, referencia FROM terminales WHERE nombre = 'Terminal Trujillo'").Scan(&direccion, &referencia)
		if err != nil || direccion != "" || referencia != "" {
			t.Fatalf("leído %q, %q, %v", direccion, referencia, err)
		}
	})
}

func TestRutas(t *testing.T) {
	pool := basedatosprueba.Migrada(t).API
	lima := insertarConID(t, pool, "INSERT INTO terminales (nombre, ciudad) VALUES ('Terminal Lima', 'Lima') RETURNING id")
	trujillo := insertarConID(t, pool, "INSERT INTO terminales (nombre, ciudad) VALUES ('Terminal Trujillo', 'Trujillo') RETURNING id")
	ruta := insertarConID(t, pool, "INSERT INTO rutas (nombre) VALUES ('Lima - Trujillo') RETURNING id")
	ejecutarSinError(t, pool, "INSERT INTO paradas (ruta_id, orden, terminal_id, minutos_desde_anterior) VALUES ($1, 1, $2, 0)", ruta, lima)

	t.Run("una ruta no pasa dos veces por la misma terminal", func(t *testing.T) {
		err := ejecutar(t, pool, "INSERT INTO paradas (ruta_id, orden, terminal_id, minutos_desde_anterior) VALUES ($1, 2, $2, 60)", ruta, lima)
		quiereCodigo(t, err, codigoRepetido)
	})

	t.Run("la primera parada no tiene minutos desde la anterior", func(t *testing.T) {
		otra := insertarConID(t, pool, "INSERT INTO rutas (nombre) VALUES ('Trujillo - Lima') RETURNING id")

		err := ejecutar(t, pool, "INSERT INTO paradas (ruta_id, orden, terminal_id, minutos_desde_anterior) VALUES ($1, 1, $2, 30)", otra, trujillo)
		quiereCodigo(t, err, codigoRestriccion)
	})

	t.Run("las paradas siguientes llevan minutos desde la anterior", func(t *testing.T) {
		err := ejecutar(t, pool, "INSERT INTO paradas (ruta_id, orden, terminal_id, minutos_desde_anterior) VALUES ($1, 2, $2, 0)", ruta, trujillo)
		quiereCodigo(t, err, codigoRestriccion)
	})

	t.Run("una parada es de una terminal que existe", func(t *testing.T) {
		err := ejecutar(t, pool, "INSERT INTO paradas (ruta_id, orden, terminal_id, minutos_desde_anterior) VALUES ($1, 2, 999, 540)", ruta)
		quiereCodigo(t, err, codigoSinReferencia)
	})
}

func TestBuses(t *testing.T) {
	pool := basedatosprueba.Migrada(t).API
	bus := insertarConID(t, pool, "INSERT INTO buses (placa, comodidades) VALUES ('ABC-123', '{wifi,baño}') RETURNING id")
	ejecutarSinError(t, pool, "INSERT INTO pisos (bus_id, numero, tipo_asiento) VALUES ($1, 1, 'Cama 160°')", bus)
	ejecutarSinError(t, pool, "INSERT INTO asientos (bus_id, numero, piso, fila, columna) VALUES ($1, 1, 1, 1, 1)", bus)

	t.Run("no repite la placa", func(t *testing.T) {
		err := ejecutar(t, pool, "INSERT INTO buses (placa) VALUES ('ABC-123')")
		quiereCodigo(t, err, codigoRepetido)
	})

	t.Run("la placa tiene tres letras o números, un guion y tres números", func(t *testing.T) {
		err := ejecutar(t, pool, "INSERT INTO buses (placa) VALUES ('abc123')")
		quiereCodigo(t, err, codigoRestriccion)
	})

	t.Run("un bus tiene uno o dos pisos", func(t *testing.T) {
		err := ejecutar(t, pool, "INSERT INTO pisos (bus_id, numero, tipo_asiento) VALUES ($1, 3, 'Semicama')", bus)
		quiereCodigo(t, err, codigoRestriccion)
	})

	t.Run("un asiento va en un piso que el bus tiene", func(t *testing.T) {
		err := ejecutar(t, pool, "INSERT INTO asientos (bus_id, numero, piso, fila, columna) VALUES ($1, 2, 2, 1, 1)", bus)
		quiereCodigo(t, err, codigoSinReferencia)
	})

	t.Run("dos asientos no ocupan el mismo lugar del mapa", func(t *testing.T) {
		err := ejecutar(t, pool, "INSERT INTO asientos (bus_id, numero, piso, fila, columna) VALUES ($1, 2, 1, 1, 1)", bus)
		quiereCodigo(t, err, codigoRepetido)
	})

	t.Run("una foto es de un bus que existe", func(t *testing.T) {
		err := ejecutar(t, pool, "INSERT INTO fotos_bus (clave, bus_id) VALUES ('originales/buses/999/frente.jpg', 999)")
		quiereCodigo(t, err, codigoSinReferencia)
	})
}

func TestSalidas(t *testing.T) {
	pool := basedatosprueba.Migrada(t).API
	ruta := insertarConID(t, pool, "INSERT INTO rutas (nombre) VALUES ('Lima - Tumbes') RETURNING id")
	bus := insertarConID(t, pool, "INSERT INTO buses (placa) VALUES ('ABC-123') RETURNING id")
	salida := insertarConID(t, pool, "INSERT INTO salidas (ruta_id, bus_id, sale_en, llega_en) VALUES ($1, $2, '2027-01-10 20:00-05', '2027-01-11 12:00-05') RETURNING id", ruta, bus)
	const otraSalida = "INSERT INTO salidas (ruta_id, bus_id, sale_en, llega_en, cancelada) VALUES ($1, $2, $3, $4, $5)"

	t.Run("un bus no está en dos salidas que se cruzan", func(t *testing.T) {
		err := ejecutar(t, pool, otraSalida, ruta, bus, "2027-01-11 08:00-05", "2027-01-12 00:00-05", false)
		quiereCodigo(t, err, codigoExclusion)
	})

	t.Run("el bus puede volver a salir cuando llega", func(t *testing.T) {
		ejecutarSinError(t, pool, otraSalida, ruta, bus, "2027-01-11 12:00-05", "2027-01-12 04:00-05", false)
	})

	t.Run("una salida cancelada no ocupa el bus", func(t *testing.T) {
		ejecutarSinError(t, pool, otraSalida, ruta, bus, "2027-01-10 21:00-05", "2027-01-11 13:00-05", true)
	})

	t.Run("una salida llega después de salir", func(t *testing.T) {
		err := ejecutar(t, pool, otraSalida, ruta, bus, "2027-02-01 20:00-05", "2027-02-01 20:00-05", false)
		quiereCodigo(t, err, codigoRestriccion)
	})

	t.Run("una tarifa tiene precio", func(t *testing.T) {
		err := ejecutar(t, pool, "INSERT INTO tarifas (salida_id, origen, destino, tipo_asiento, precio_centimos) VALUES ($1, 2, 3, 'Cama 160°', 0)", salida)
		quiereCodigo(t, err, codigoRestriccion)
	})

	t.Run("una tarifa va de una parada a otra más adelante", func(t *testing.T) {
		err := ejecutar(t, pool, "INSERT INTO tarifas (salida_id, origen, destino, tipo_asiento, precio_centimos) VALUES ($1, 3, 2, 'Cama 160°', 4500)", salida)
		quiereCodigo(t, err, codigoRestriccion)
	})

	t.Run("no repite la tarifa de un tramo y tipo de asiento", func(t *testing.T) {
		const tarifa = "INSERT INTO tarifas (salida_id, origen, destino, tipo_asiento, precio_centimos) VALUES ($1, 2, 3, 'Cama 160°', $2)"
		ejecutarSinError(t, pool, tarifa, salida, 4500)

		err := ejecutar(t, pool, tarifa, salida, 5000)
		quiereCodigo(t, err, codigoRepetido)
	})
}

func TestAsientosVendidos(t *testing.T) {
	pool := basedatosprueba.Migrada(t).API
	ruta := insertarConID(t, pool, "INSERT INTO rutas (nombre) VALUES ('Lima - Tumbes') RETURNING id")
	bus := insertarConID(t, pool, "INSERT INTO buses (placa) VALUES ('ABC-123') RETURNING id")
	salida := insertarConID(t, pool, "INSERT INTO salidas (ruta_id, bus_id, sale_en, llega_en) VALUES ($1, $2, '2027-01-10 20:00-05', '2027-01-11 12:00-05') RETURNING id", ruta, bus)
	const vender = "INSERT INTO asientos_vendidos (salida_id, asiento, origen, destino) VALUES ($1, $2, $3, $4)"

	t.Run("el mismo asiento se vende en tramos que no se cruzan", func(t *testing.T) {
		ejecutarSinError(t, pool, vender, salida, 12, 1, 2)
		ejecutarSinError(t, pool, vender, salida, 12, 2, 4)
	})

	t.Run("un asiento vendido es de una salida que existe", func(t *testing.T) {
		err := ejecutar(t, pool, vender, 999, 12, 1, 2)
		quiereCodigo(t, err, codigoSinReferencia)
	})

	t.Run("se vende de una parada a otra más adelante", func(t *testing.T) {
		err := ejecutar(t, pool, vender, salida, 13, 3, 3)
		quiereCodigo(t, err, codigoRestriccion)
	})
}

func TestCambios(t *testing.T) {
	pool := basedatosprueba.Migrada(t).API
	cambio := insertarConID(t, pool, "INSERT INTO cambios (entidad, entidad_id, accion, hecho_por, detalle) VALUES ('salida', 1, 'cambiar_bus', 'admin@puriy.pe', '{\"bus\": 2}') RETURNING id")

	t.Run("la API no puede corregir un cambio ya registrado", func(t *testing.T) {
		err := ejecutar(t, pool, "UPDATE cambios SET hecho_por = 'otro@puriy.pe' WHERE id = $1", cambio)
		quiereCodigo(t, err, codigoSinPrivilegios)
	})

	t.Run("la API no puede borrar un cambio ya registrado", func(t *testing.T) {
		err := ejecutar(t, pool, "DELETE FROM cambios WHERE id = $1", cambio)
		quiereCodigo(t, err, codigoSinPrivilegios)
	})

	t.Run("cada cambio dice quién lo hizo", func(t *testing.T) {
		err := ejecutar(t, pool, "INSERT INTO cambios (entidad, entidad_id, accion, hecho_por) VALUES ('ruta', 1, 'crear', '')")
		quiereCodigo(t, err, codigoRestriccion)
	})
}

func TestTerminalesDeSalida(t *testing.T) {
	pool := basedatosprueba.Migrada(t).API
	norte := insertarConID(t, pool, "INSERT INTO terminales (nombre, ciudad) VALUES ('Terminal Lima Norte', 'Lima') RETURNING id")
	ruta := insertarConID(t, pool, "INSERT INTO rutas (nombre) VALUES ('Lima - Tumbes') RETURNING id")
	bus := insertarConID(t, pool, "INSERT INTO buses (placa) VALUES ('ABC-123') RETURNING id")
	salida := insertarConID(t, pool, "INSERT INTO salidas (ruta_id, bus_id, sale_en, llega_en) VALUES ($1, $2, '2027-01-10 20:00-05', '2027-01-11 12:00-05') RETURNING id", ruta, bus)
	const cambiar = "INSERT INTO terminales_de_salida (salida_id, orden, terminal_id) VALUES ($1, $2, $3)"

	t.Run("una parada de la salida tiene una sola terminal", func(t *testing.T) {
		ejecutarSinError(t, pool, cambiar, salida, 1, norte)

		err := ejecutar(t, pool, cambiar, salida, 1, norte)
		quiereCodigo(t, err, codigoRepetido)
	})

	t.Run("la terminal existe", func(t *testing.T) {
		err := ejecutar(t, pool, cambiar, salida, 2, 999)
		quiereCodigo(t, err, codigoSinReferencia)
	})

	t.Run("la parada se cuenta desde uno", func(t *testing.T) {
		err := ejecutar(t, pool, cambiar, salida, 0, norte)
		quiereCodigo(t, err, codigoRestriccion)
	})
}

// planSinRecorrer devuelve el plan de la consulta con el recorrido completo de las tablas apagado,
// así se ve si PostgreSQL puede usar un índice aunque las tablas de la prueba sean chicas.
func planSinRecorrer(t *testing.T, sql string) string {
	t.Helper()
	pool := basedatosprueba.Migrada(t).API
	conexion, err := pool.Acquire(t.Context())
	if err != nil {
		t.Fatalf("Acquire() = %v", err)
	}
	defer conexion.Release()
	if _, err := conexion.Exec(t.Context(), "SET enable_seqscan = off"); err != nil {
		t.Fatalf("SET enable_seqscan = %v", err)
	}
	filas, err := conexion.Query(t.Context(), "EXPLAIN (FORMAT TEXT) "+sql)
	if err != nil {
		t.Fatalf("EXPLAIN = %v", err)
	}
	lineas, err := pgx.CollectRows(filas, pgx.RowTo[string])
	if err != nil {
		t.Fatalf("leer el plan: %v", err)
	}
	return strings.Join(lineas, " | ")
}

// La búsqueda pide las salidas que están en camino durante un día; sin el índice, PostgreSQL
// recorre todas las salidas, también las de meses pasados.
func TestSalidasEnCamino(t *testing.T) {
	plan := planSinRecorrer(t, `SELECT id FROM salidas s
		WHERE NOT s.cancelada AND tstzrange(s.sale_en, s.llega_en) && tstzrange(now(), now() + interval '1 day')`)

	if !strings.Contains(plan, "salidas_en_camino") {
		t.Errorf("el plan de la búsqueda por día es %q, quiere que use el índice salidas_en_camino", plan)
	}
}

// La conciliación busca cada 5 minutos los pagos sin resolver; sin el índice, PostgreSQL recorre
// todos los pagos, también los de años de ventas.
func TestPagosSinResolver(t *testing.T) {
	plan := planSinRecorrer(t, `SELECT id FROM pagos
		WHERE estado IN ('en_curso', 'en_revision') AND creado_en <= now() - interval '2 minutes'`)

	if !strings.Contains(plan, "pagos_sin_resolver") {
		t.Errorf("el plan de la conciliación es %q, quiere que use el índice pagos_sin_resolver", plan)
	}
}

// El panel lee las ventas de una cuenta; sin el índice, PostgreSQL recorre las de todas.
func TestVentasPorTitular(t *testing.T) {
	plan := planSinRecorrer(t, `SELECT id FROM ventas WHERE titular = 'cuenta:ana' ORDER BY creado_en DESC`)

	if !strings.Contains(plan, "ventas_por_titular") {
		t.Errorf("el plan de las ventas de una cuenta es %q, quiere que use el índice ventas_por_titular", plan)
	}
}

// Cada viaje del panel lee sus asientos; sin el índice, PostgreSQL recorre todos los asientos
// vendidos una vez por viaje.
func TestAsientosPorVenta(t *testing.T) {
	plan := planSinRecorrer(t, `SELECT asiento FROM asientos_vendidos WHERE venta_id = '00000000-0000-0000-0000-000000000000'`)

	if !strings.Contains(plan, "asientos_vendidos_por_venta") {
		t.Errorf("el plan de los asientos de una venta es %q, quiere que use el índice asientos_vendidos_por_venta", plan)
	}
}

func ejecutar(t *testing.T, pool *pgxpool.Pool, sql string, argumentos ...any) error {
	t.Helper()
	_, err := pool.Exec(t.Context(), sql, argumentos...)
	return err
}

func ejecutarSinError(t *testing.T, pool *pgxpool.Pool, sql string, argumentos ...any) {
	t.Helper()
	if err := ejecutar(t, pool, sql, argumentos...); err != nil {
		t.Fatalf("Exec(%q) = %v, quiere nil", sql, err)
	}
}

func insertarConID(t *testing.T, pool *pgxpool.Pool, sql string, argumentos ...any) int64 {
	t.Helper()
	var id int64
	if err := pool.QueryRow(t.Context(), sql, argumentos...).Scan(&id); err != nil {
		t.Fatalf("QueryRow(%q) = %v, quiere nil", sql, err)
	}
	return id
}

// quiereIndice revisa que la tabla tenga un índice que empiece por esas columnas.
func quiereIndice(t *testing.T, pool *pgxpool.Pool, tabla, columnas string) {
	t.Helper()
	var hay bool
	err := pool.QueryRow(t.Context(), "SELECT EXISTS (SELECT 1 FROM pg_indexes WHERE tablename = $1 AND indexdef LIKE '%(' || $2 || '%')", tabla, columnas).Scan(&hay)
	if err != nil || !hay {
		t.Errorf("índice de %s sobre (%s) = (%v, %v), quiere que exista", tabla, columnas, hay, err)
	}
}

func quiereCodigo(t *testing.T, err error, codigo string) {
	t.Helper()
	var errPG *pgconn.PgError
	if !errors.As(err, &errPG) || errPG.Code != codigo {
		t.Errorf("error = %v, quiere el código %s de PostgreSQL", err, codigo)
	}
}

func TestAsientosPreferenciales(t *testing.T) {
	pool := basedatosprueba.Migrada(t).API
	bus := insertarConID(t, pool, "INSERT INTO buses (placa) VALUES ('ABC-123') RETURNING id")
	ejecutarSinError(t, pool, "INSERT INTO pisos (bus_id, numero, tipo_asiento) VALUES ($1, 1, 'Cama 160°'), ($1, 2, 'Semicama 140°')", bus)
	ejecutarSinError(t, pool, "INSERT INTO asientos (bus_id, numero, piso, fila, columna) VALUES ($1, 1, 1, 1, 1), ($1, 2, 1, 2, 1), ($1, 3, 2, 1, 1)", bus)

	t.Run("solo la primera fila del primer piso es preferencial", func(t *testing.T) {
		var numeros []int32
		if err := pool.QueryRow(t.Context(), "SELECT array_agg(numero ORDER BY numero) FROM asientos WHERE preferencial").Scan(&numeros); err != nil {
			t.Fatalf("leer los asientos preferenciales: %v", err)
		}
		if len(numeros) != 1 || numeros[0] != 1 {
			t.Errorf("asientos preferenciales = %v, quiere [1]", numeros)
		}
	})
}

func TestCompras(t *testing.T) {
	pool := basedatosprueba.Migrada(t).API
	salida := insertarSalida(t, pool)
	const comprar = "INSERT INTO compras (salida_id, origen, destino, titular, vence_en) VALUES ($1, $2, $3, $4, now())"

	t.Run("va de una parada a otra más adelante", func(t *testing.T) {
		quiereCodigo(t, ejecutar(t, pool, comprar, salida, 2, 2, "sub-1"), codigoRestriccion)
	})

	t.Run("dice de quién es", func(t *testing.T) {
		quiereCodigo(t, ejecutar(t, pool, comprar, salida, 1, 2, ""), codigoRestriccion)
	})
}

func insertarSalida(t *testing.T, pool *pgxpool.Pool) int64 {
	t.Helper()
	ruta := insertarConID(t, pool, "INSERT INTO rutas (nombre) VALUES ('Lima - Tumbes') RETURNING id")
	bus := insertarConID(t, pool, "INSERT INTO buses (placa) VALUES ('ABC-123') RETURNING id")
	return insertarConID(t, pool, "INSERT INTO salidas (ruta_id, bus_id, sale_en, llega_en) VALUES ($1, $2, '2027-01-10 20:00-05', '2027-01-11 12:00-05') RETURNING id", ruta, bus)
}

func TestApartados(t *testing.T) {
	pool := basedatosprueba.Migrada(t).API
	salida := insertarSalida(t, pool)
	compra := func(titular string) string {
		var id string
		err := pool.QueryRow(t.Context(), "INSERT INTO compras (salida_id, origen, destino, titular, vence_en) VALUES ($1, 1, 4, $2, now()) RETURNING id", salida, titular).Scan(&id)
		if err != nil {
			t.Fatalf("insertar la compra: %v", err)
		}
		return id
	}
	primera, segunda := compra("sub-1"), compra("sub-2")
	const apartar = "INSERT INTO apartados (compra_id, salida_id, asiento, origen, destino) VALUES ($1, $2, $3, $4, $5)"
	ejecutarSinError(t, pool, apartar, primera, salida, 12, 1, 2)

	t.Run("dos compras no apartan el mismo asiento en tramos que se cruzan", func(t *testing.T) {
		quiereCodigo(t, ejecutar(t, pool, apartar, segunda, salida, 12, 1, 3), codigoExclusion)
	})

	t.Run("el mismo asiento se aparta en un tramo que no se cruza", func(t *testing.T) {
		ejecutarSinError(t, pool, apartar, segunda, salida, 12, 2, 4)
	})

	t.Run("borrar la compra suelta sus asientos", func(t *testing.T) {
		ejecutarSinError(t, pool, "DELETE FROM compras WHERE id = $1", primera)

		ejecutarSinError(t, pool, apartar, compra("sub-3"), salida, 12, 1, 2)
	})
}

func TestPasajeros(t *testing.T) {
	pool := basedatosprueba.Migrada(t).API
	salida := insertarSalida(t, pool)
	compraCon := func(titular string, asiento int) string {
		var id string
		err := pool.QueryRow(t.Context(), "INSERT INTO compras (salida_id, origen, destino, titular, vence_en) VALUES ($1, 1, 4, $2, now()) RETURNING id", salida, titular).Scan(&id)
		if err != nil {
			t.Fatalf("insertar la compra: %v", err)
		}
		ejecutarSinError(t, pool, "INSERT INTO apartados (compra_id, salida_id, asiento, origen, destino) VALUES ($1, $2, $3, 1, 4)", id, salida, asiento)
		return id
	}
	primera, segunda := compraCon("sub-1", 1), compraCon("sub-2", 2)
	const viajar = "INSERT INTO pasajeros (compra_id, salida_id, asiento, origen, destino, huella, datos) VALUES ($1, $2, $3, $4, $5, '\\x0a'::bytea, '\\x0b'::bytea)"
	ejecutarSinError(t, pool, viajar, primera, salida, 1, 1, 4)

	t.Run("un documento no va dos veces en el mismo tramo de una salida", func(t *testing.T) {
		quiereCodigo(t, ejecutar(t, pool, viajar, segunda, salida, 2, 2, 3), codigoExclusion)
	})

	t.Run("el pasajero ocupa un asiento apartado por su compra", func(t *testing.T) {
		const otraPersona = "INSERT INTO pasajeros (compra_id, salida_id, asiento, origen, destino, huella, datos) VALUES ($1, $2, 9, 1, 4, 'otra'::bytea, 'datos'::bytea)"
		quiereCodigo(t, ejecutar(t, pool, otraPersona, segunda, salida), codigoSinReferencia)
	})

	t.Run("soltar el asiento borra sus datos", func(t *testing.T) {
		ejecutarSinError(t, pool, "DELETE FROM apartados WHERE compra_id = $1", primera)

		ejecutarSinError(t, pool, viajar, segunda, salida, 2, 1, 4)
	})
}

func TestContactos(t *testing.T) {
	pool := basedatosprueba.Migrada(t).API
	salida := insertarSalida(t, pool)
	var compra string
	if err := pool.QueryRow(t.Context(), "INSERT INTO compras (salida_id, origen, destino, titular, vence_en) VALUES ($1, 1, 4, 'sub-1', now()) RETURNING id", salida).Scan(&compra); err != nil {
		t.Fatalf("insertar la compra: %v", err)
	}
	const guardar = "INSERT INTO contactos (compra_id, datos) VALUES ($1, '\\x0a'::bytea)"
	ejecutarSinError(t, pool, guardar, compra)

	t.Run("una compra tiene un solo contacto", func(t *testing.T) {
		quiereCodigo(t, ejecutar(t, pool, guardar, compra), codigoRepetido)
	})

	t.Run("guarda la huella del correo y del documento de quien compra", func(t *testing.T) {
		ejecutarSinError(t, pool, "UPDATE contactos SET huella_correo = $2, huella_documento = $3 WHERE compra_id = $1", compra, []byte("correo"), []byte("documento"))
		var correo, documento []byte
		err := pool.QueryRow(t.Context(), "SELECT huella_correo, huella_documento FROM contactos WHERE compra_id = $1", compra).Scan(&correo, &documento)
		if err != nil || string(correo) != "correo" || string(documento) != "documento" {
			t.Fatalf("leído %q, %q, %v", correo, documento, err)
		}
	})

	t.Run("cuenta las compras de un correo o un documento sin recorrer la tabla", func(t *testing.T) {
		quiereIndice(t, pool, "contactos", "huella_correo")
		quiereIndice(t, pool, "contactos", "huella_documento")
	})

	t.Run("se borra con su compra", func(t *testing.T) {
		ejecutarSinError(t, pool, "DELETE FROM compras WHERE id = $1", compra)
		var quedan int
		if err := pool.QueryRow(t.Context(), "SELECT count(*) FROM contactos").Scan(&quedan); err != nil || quedan != 0 {
			t.Errorf("contactos = (%d, %v), quiere 0", quedan, err)
		}
	})
}

func TestPagosYVentas(t *testing.T) {
	pool := basedatosprueba.Migrada(t).API
	salida := insertarSalida(t, pool)
	const pagar = `INSERT INTO pagos (compra_id, titular, salida_id, origen, destino, monto_centimos, estado, detalle)
		VALUES ($1, 'sub-1', $2, 1, 2, 4500, $3, '{}')`
	const compra = "11111111-1111-1111-1111-111111111111"
	ejecutarSinError(t, pool, pagar, compra, salida, "rechazado")
	ejecutarSinError(t, pool, pagar, compra, salida, "en_curso")

	t.Run("una compra no tiene dos cobros en marcha", func(t *testing.T) {
		quiereCodigo(t, ejecutar(t, pool, pagar, compra, salida, "en_curso"), codigoRepetido)
		quiereCodigo(t, ejecutar(t, pool, pagar, compra, salida, "aprobado"), codigoRepetido)
	})

	t.Run("el estado es uno conocido", func(t *testing.T) {
		quiereCodigo(t, ejecutar(t, pool, pagar, "22222222-2222-2222-2222-222222222222", salida, "pagado"), codigoRestriccion)
	})

	var pago string
	if err := pool.QueryRow(t.Context(), "SELECT id FROM pagos LIMIT 1").Scan(&pago); err != nil {
		t.Fatalf("leer el pago: %v", err)
	}
	const vender = "INSERT INTO ventas (codigo, pago_id, salida_id, origen, destino, titular, total_centimos, contacto) VALUES ($1, $2, $3, 1, 2, 'sub-1', 4500, '\\x0a'::bytea)"

	t.Run("el código de reserva tiene 6 caracteres", func(t *testing.T) {
		quiereCodigo(t, ejecutar(t, pool, vender, "ABC12", pago, salida), codigoRestriccion)
		ejecutarSinError(t, pool, vender, "ABC234", pago, salida)
	})

	t.Run("guarda las huellas del contacto para encontrar la venta sin cuenta", func(t *testing.T) {
		ejecutarSinError(t, pool, "UPDATE ventas SET huella_correo = $2, huella_documento = $3 WHERE codigo = $1", "ABC234", []byte("correo"), []byte("documento"))
		var codigo string
		err := pool.QueryRow(t.Context(), "SELECT codigo FROM ventas WHERE huella_correo = $1 AND huella_documento = $2", []byte("correo"), []byte("documento")).Scan(&codigo)
		if err != nil || codigo != "ABC234" {
			t.Fatalf("leído %q, %v", codigo, err)
		}
		quiereIndice(t, pool, "ventas", "huella_correo, huella_documento")
	})

	t.Run("un asiento se vende una sola vez en un tramo", func(t *testing.T) {
		const asiento = "INSERT INTO asientos_vendidos (salida_id, asiento, origen, destino, huella) VALUES ($1, $2, $3, $4, $5)"
		ejecutarSinError(t, pool, asiento, salida, 12, 1, 3, []byte("a"))
		quiereCodigo(t, ejecutar(t, pool, asiento, salida, 12, 2, 4, []byte("b")), codigoExclusion)
		quiereCodigo(t, ejecutar(t, pool, asiento, salida, 13, 2, 4, []byte("a")), codigoExclusion)
		ejecutarSinError(t, pool, asiento, salida, 12, 3, 4, []byte("a"))
	})
}

func TestSeries(t *testing.T) {
	pool := basedatosprueba.Migrada(t).API

	t.Run("la boleta y la factura empiezan sin números usados", func(t *testing.T) {
		filas, err := pool.Query(t.Context(), "SELECT serie, ultimo FROM series ORDER BY serie")
		if err != nil {
			t.Fatalf("leer las series: %v", err)
		}
		series, err := pgx.CollectRows(filas, pgx.RowToMap)
		if err != nil {
			t.Fatalf("leer las series: %v", err)
		}
		if len(series) != 2 || series[0]["serie"] != "B001" || series[1]["serie"] != "F001" || series[0]["ultimo"] != int32(0) || series[1]["ultimo"] != int32(0) {
			t.Errorf("series = %v, quiere B001 y F001 en cero", series)
		}
	})

	t.Run("la API no crea ni borra series", func(t *testing.T) {
		quiereCodigo(t, ejecutar(t, pool, "INSERT INTO series (serie) VALUES ('B002')"), codigoSinPrivilegios)
		quiereCodigo(t, ejecutar(t, pool, "DELETE FROM series"), codigoSinPrivilegios)
	})

	t.Run("el número no pasa de ocho cifras", func(t *testing.T) {
		quiereCodigo(t, ejecutar(t, pool, "UPDATE series SET ultimo = 100000000 WHERE serie = 'B001'"), codigoRestriccion)
	})
}

func TestComprobantes(t *testing.T) {
	pool := basedatosprueba.Migrada(t).API
	salida := insertarSalida(t, pool)
	var venta string
	err := pool.QueryRow(t.Context(), `WITH pago AS (
			INSERT INTO pagos (compra_id, titular, salida_id, origen, destino, monto_centimos, estado, detalle)
			VALUES (gen_random_uuid(), 'sub-1', $1, 1, 2, 4500, 'aprobado', '{}') RETURNING id)
		INSERT INTO ventas (codigo, pago_id, salida_id, origen, destino, titular, total_centimos, contacto)
		SELECT 'ABC234', id, $1, 1, 2, 'sub-1', 4500, '\x0a'::bytea FROM pago RETURNING id`, salida).Scan(&venta)
	if err != nil {
		t.Fatalf("guardar la venta: %v", err)
	}
	const emitir = "INSERT INTO comprobantes (venta_id, tipo, serie, numero) VALUES ($1, $2, $3, $4)"
	ejecutarSinError(t, pool, emitir, venta, "boleta", "B001", 1)

	t.Run("una venta tiene un solo comprobante", func(t *testing.T) {
		quiereCodigo(t, ejecutar(t, pool, emitir, venta, "factura", "F001", 1), codigoRepetido)
	})

	t.Run("una serie no repite un número", func(t *testing.T) {
		quiereCodigo(t, ejecutar(t, pool, emitir, venta, "nota_credito", "B001", 1), codigoRepetido)
	})

	t.Run("la serie existe", func(t *testing.T) {
		quiereCodigo(t, ejecutar(t, pool, emitir, venta, "nota_credito", "B999", 1), codigoSinReferencia)
	})

	t.Run("una venta tiene una sola nota de crédito", func(t *testing.T) {
		ejecutarSinError(t, pool, emitir, venta, "nota_credito", "B001", 2)
		quiereCodigo(t, ejecutar(t, pool, emitir, venta, "nota_credito", "B001", 3), codigoRepetido)
	})

	t.Run("el tipo es uno conocido", func(t *testing.T) {
		quiereCodigo(t, ejecutar(t, pool, emitir, venta, "ticket", "B001", 4), codigoRestriccion)
	})

	t.Run("nace en emisión", func(t *testing.T) {
		var estado string
		if err := pool.QueryRow(t.Context(), "SELECT estado FROM comprobantes WHERE numero = 1").Scan(&estado); err != nil || estado != "en_emision" {
			t.Errorf("estado = %q, %v; quiere en_emision", estado, err)
		}
	})

	t.Run("emitido guarda dónde quedaron sus archivos", func(t *testing.T) {
		const marcar = "UPDATE comprobantes SET estado = 'emitido', emitido_en = now(), pdf = $1, xml = $2, constancia = $3 WHERE numero = 1"
		quiereCodigo(t, ejecutar(t, pool, marcar, "", "", ""), codigoRestriccion)
		ejecutarSinError(t, pool, marcar, "ventas/v/B001-1.pdf", "ventas/v/B001-1.xml", "ventas/v/R-B001-1.xml")
	})

	t.Run("la API no borra un comprobante", func(t *testing.T) {
		quiereCodigo(t, ejecutar(t, pool, "DELETE FROM comprobantes"), codigoSinPrivilegios)
	})
}

// insertarVenta guarda un pago aprobado y su venta, como lo hace TestComprobantes, y devuelve el id de la venta.
func insertarVenta(t *testing.T, pool *pgxpool.Pool, salida int64, codigo string) string {
	t.Helper()
	var venta string
	err := pool.QueryRow(t.Context(), `WITH pago AS (
			INSERT INTO pagos (compra_id, titular, salida_id, origen, destino, monto_centimos, estado, detalle)
			VALUES (gen_random_uuid(), 'sub-1', $1, 1, 2, 4500, 'aprobado', '{}') RETURNING id)
		INSERT INTO ventas (codigo, pago_id, salida_id, origen, destino, titular, total_centimos, contacto)
		SELECT $2, id, $1, 1, 2, 'sub-1', 4500, '\x0a'::bytea FROM pago RETURNING id`, salida, codigo).Scan(&venta)
	if err != nil {
		t.Fatalf("guardar la venta: %v", err)
	}
	return venta
}

func TestAnulaciones(t *testing.T) {
	pool := basedatosprueba.Migrada(t).API
	salida := insertarSalida(t, pool)
	venta := insertarVenta(t, pool, salida, "ABC234")
	const anular = "INSERT INTO anulaciones (venta_id, motivo, hecho_por) VALUES ($1, $2, $3)"
	ejecutarSinError(t, pool, anular, venta, "el pasajero no viaja", "supervisor-1")

	t.Run("una venta se anula una sola vez", func(t *testing.T) {
		quiereCodigo(t, ejecutar(t, pool, anular, venta, "otro motivo", "supervisor-2"), codigoRepetido)
	})

	t.Run("el motivo es obligatorio", func(t *testing.T) {
		otra := insertarVenta(t, pool, salida, "BCD345")
		quiereCodigo(t, ejecutar(t, pool, anular, otra, "", "supervisor-1"), codigoRestriccion)
		quiereCodigo(t, ejecutar(t, pool, anular, otra, "   ", "supervisor-1"), codigoRestriccion)
	})

	t.Run("cada anulación dice quién la hizo", func(t *testing.T) {
		otra := insertarVenta(t, pool, salida, "CDE456")
		quiereCodigo(t, ejecutar(t, pool, anular, otra, "motivo", ""), codigoRestriccion)
	})

	t.Run("la venta existe", func(t *testing.T) {
		quiereCodigo(t, ejecutar(t, pool, anular, "00000000-0000-0000-0000-000000000000", "motivo", "supervisor-1"), codigoSinReferencia)
	})

	t.Run("la API no puede corregir una anulación", func(t *testing.T) {
		quiereCodigo(t, ejecutar(t, pool, "UPDATE anulaciones SET motivo = 'otro' WHERE venta_id = $1", venta), codigoSinPrivilegios)
	})

	t.Run("la API no puede borrar una anulación", func(t *testing.T) {
		quiereCodigo(t, ejecutar(t, pool, "DELETE FROM anulaciones WHERE venta_id = $1", venta), codigoSinPrivilegios)
	})
}

func TestAsientosAnulados(t *testing.T) {
	pool := basedatosprueba.Migrada(t).API
	salida := insertarSalida(t, pool)
	primera := insertarVenta(t, pool, salida, "ABC234")
	segunda := insertarVenta(t, pool, salida, "BCD345")
	sinAnular := insertarVenta(t, pool, salida, "CDE456")
	const anular = "INSERT INTO anulaciones (venta_id, motivo, hecho_por) VALUES ($1, 'no viaja', 'supervisor-1')"
	const guardar = `INSERT INTO asientos_anulados (venta_id, salida_id, asiento, origen, destino, precio_centimos, huella, datos)
		VALUES ($1, $2, $3, 1, 2, $4, '\x01'::bytea, '\x02'::bytea)`
	ejecutarSinError(t, pool, anular, primera)
	ejecutarSinError(t, pool, anular, segunda)
	ejecutarSinError(t, pool, guardar, primera, salida, 1, 4500)

	t.Run("el mismo asiento se anula en ventas distintas", func(t *testing.T) {
		ejecutarSinError(t, pool, guardar, segunda, salida, 1, 4500)
	})

	t.Run("solo se guardan asientos de una venta anulada", func(t *testing.T) {
		quiereCodigo(t, ejecutar(t, pool, guardar, sinAnular, salida, 1, 4500), codigoSinReferencia)
	})

	t.Run("una venta no repite un asiento", func(t *testing.T) {
		quiereCodigo(t, ejecutar(t, pool, guardar, primera, salida, 1, 4500), codigoRepetido)
	})

	t.Run("el precio es mayor que cero", func(t *testing.T) {
		quiereCodigo(t, ejecutar(t, pool, guardar, primera, salida, 2, 0), codigoRestriccion)
	})

	t.Run("la API no puede corregir un asiento anulado", func(t *testing.T) {
		quiereCodigo(t, ejecutar(t, pool, "UPDATE asientos_anulados SET precio_centimos = 1 WHERE venta_id = $1", primera), codigoSinPrivilegios)
	})

	t.Run("la API no puede borrar un asiento anulado", func(t *testing.T) {
		quiereCodigo(t, ejecutar(t, pool, "DELETE FROM asientos_anulados WHERE venta_id = $1", primera), codigoSinPrivilegios)
	})
}

func TestRegistros(t *testing.T) {
	pool := basedatosprueba.Migrada(t).API
	const registrar = "INSERT INTO registros (usuario, huella, datos, terminos_version, terminos_aceptados_en) VALUES ($1, '\\x0a'::bytea, '\\x0b'::bytea, '2026-12', now())"
	ejecutarSinError(t, pool, registrar, "6f1c1b4e-0000-4000-8000-000000000001")

	t.Run("una cuenta de Cognito tiene un solo registro pendiente", func(t *testing.T) {
		quiereCodigo(t, ejecutar(t, pool, registrar, "6f1c1b4e-0000-4000-8000-000000000001"), codigoRepetido)
	})

	t.Run("dos personas pueden dejar pendiente el mismo documento hasta que una confirme", func(t *testing.T) {
		ejecutarSinError(t, pool, registrar, "6f1c1b4e-0000-4000-8000-000000000002")
	})
}

func TestPerfiles(t *testing.T) {
	pool := basedatosprueba.Migrada(t).API
	const crear = "INSERT INTO perfiles (usuario, huella, datos, terminos_version, terminos_aceptados_en) VALUES ($1, $2::bytea, '\\x0b'::bytea, '2026-12', now())"
	ejecutarSinError(t, pool, crear, "6f1c1b4e-0000-4000-8000-000000000001", "\\x0a")

	t.Run("un documento tiene una sola cuenta", func(t *testing.T) {
		quiereCodigo(t, ejecutar(t, pool, crear, "6f1c1b4e-0000-4000-8000-000000000002", "\\x0a"), codigoRepetido)
	})

	t.Run("una cuenta tiene un solo perfil", func(t *testing.T) {
		quiereCodigo(t, ejecutar(t, pool, crear, "6f1c1b4e-0000-4000-8000-000000000001", "\\x0c"), codigoRepetido)
	})
}

func TestEmbarques(t *testing.T) {
	pool := basedatosprueba.Migrada(t).API
	salida := insertarSalida(t, pool)
	venta := insertarVenta(t, pool, salida, "ABC234")
	const embarcar = "INSERT INTO embarques (venta_id, asiento, salida_id, hecho_por) VALUES ($1, $2, $3, $4)"
	ejecutarSinError(t, pool, embarcar, venta, 1, salida, "agente-1")

	t.Run("un boleto embarca una sola vez", func(t *testing.T) {
		quiereCodigo(t, ejecutar(t, pool, embarcar, venta, 1, salida, "agente-2"), codigoRepetido)
	})

	t.Run("otro asiento de la misma venta embarca aparte", func(t *testing.T) {
		ejecutarSinError(t, pool, embarcar, venta, 2, salida, "agente-1")
	})

	t.Run("la venta existe", func(t *testing.T) {
		quiereCodigo(t, ejecutar(t, pool, embarcar, "00000000-0000-0000-0000-000000000000", 1, salida, "agente-1"), codigoSinReferencia)
	})

	t.Run("cada embarque dice quién lo hizo", func(t *testing.T) {
		quiereCodigo(t, ejecutar(t, pool, embarcar, venta, 3, salida, ""), codigoRestriccion)
	})

	t.Run("la API no puede corregir un embarque", func(t *testing.T) {
		quiereCodigo(t, ejecutar(t, pool, "UPDATE embarques SET hecho_por = 'otro' WHERE venta_id = $1", venta), codigoSinPrivilegios)
	})

	t.Run("la API no puede borrar un embarque", func(t *testing.T) {
		quiereCodigo(t, ejecutar(t, pool, "DELETE FROM embarques WHERE venta_id = $1", venta), codigoSinPrivilegios)
	})
}

func TestBoletos(t *testing.T) {
	pool := basedatosprueba.Migrada(t).API
	salida := insertarSalida(t, pool)
	venta := insertarVenta(t, pool, salida, "BCD345")
	const anotar = "INSERT INTO boletos (venta_id, asiento, clave) VALUES ($1, $2, $3)"
	ejecutarSinError(t, pool, anotar, venta, 1, "boletos/"+venta+"/1.pdf")

	t.Run("cada pasajero de una venta tiene un solo boleto", func(t *testing.T) {
		quiereCodigo(t, ejecutar(t, pool, anotar, venta, 1, "boletos/otra.pdf"), codigoRepetido)
	})

	t.Run("otro asiento de la misma venta tiene el suyo", func(t *testing.T) {
		ejecutarSinError(t, pool, anotar, venta, 2, "boletos/"+venta+"/2.pdf")
	})

	t.Run("la venta existe", func(t *testing.T) {
		quiereCodigo(t, ejecutar(t, pool, anotar, "00000000-0000-0000-0000-000000000000", 1, "boletos/x.pdf"), codigoSinReferencia)
	})

	t.Run("el boleto dice dónde quedó su archivo", func(t *testing.T) {
		quiereCodigo(t, ejecutar(t, pool, anotar, venta, 3, ""), codigoRestriccion)
	})
}

func TestCierresDeEmbarque(t *testing.T) {
	pool := basedatosprueba.Migrada(t).API
	salida := insertarSalida(t, pool)
	const cerrar = "INSERT INTO cierres_de_embarque (salida_id, cerrado_en) VALUES ($1, '2027-01-11 00:10-05')"
	ejecutarSinError(t, pool, cerrar, salida)

	t.Run("una salida se cierra una sola vez", func(t *testing.T) {
		quiereCodigo(t, ejecutar(t, pool, cerrar, salida), codigoRepetido)
	})

	t.Run("la salida existe", func(t *testing.T) {
		quiereCodigo(t, ejecutar(t, pool, cerrar, -1), codigoSinReferencia)
	})

	t.Run("la API anota cuándo guardó el manifiesto", func(t *testing.T) {
		ejecutarSinError(t, pool, "UPDATE cierres_de_embarque SET manifiesto_en = '2027-01-11 00:12-05' WHERE salida_id = $1", salida)
	})

	t.Run("el manifiesto se guarda después del cierre", func(t *testing.T) {
		quiereCodigo(t, ejecutar(t, pool, "UPDATE cierres_de_embarque SET manifiesto_en = '2027-01-10 00:00-05' WHERE salida_id = $1", salida), codigoRestriccion)
	})

	t.Run("la API no puede cambiar la hora del cierre", func(t *testing.T) {
		quiereCodigo(t, ejecutar(t, pool, "UPDATE cierres_de_embarque SET cerrado_en = '2027-01-11 00:11-05' WHERE salida_id = $1", salida), codigoSinPrivilegios)
	})

	t.Run("la API no puede borrar un cierre", func(t *testing.T) {
		quiereCodigo(t, ejecutar(t, pool, "DELETE FROM cierres_de_embarque WHERE salida_id = $1", salida), codigoSinPrivilegios)
	})
}

func TestCorreosDeVenta(t *testing.T) {
	pool := basedatosprueba.Migrada(t).API
	salida := insertarSalida(t, pool)
	venta := insertarVenta(t, pool, salida, "CDE456")
	const anotar = "INSERT INTO correos_de_venta (venta_id, enviado_en) VALUES ($1, '2027-01-10 12:00-05')"
	ejecutarSinError(t, pool, anotar, venta)

	t.Run("una venta tiene un solo correo", func(t *testing.T) {
		quiereCodigo(t, ejecutar(t, pool, anotar, venta), codigoRepetido)
	})

	t.Run("la venta existe", func(t *testing.T) {
		quiereCodigo(t, ejecutar(t, pool, anotar, "00000000-0000-0000-0000-000000000000"), codigoSinReferencia)
	})

	t.Run("si SES falla, la Lambda suelta el correo para reintentarlo", func(t *testing.T) {
		ejecutarSinError(t, pool, "DELETE FROM correos_de_venta WHERE venta_id = $1", venta)
	})
}

func TestCorreosDeAnulacion(t *testing.T) {
	pool := basedatosprueba.Migrada(t).API
	venta := insertarVenta(t, pool, insertarSalida(t, pool), "CDE456")
	const anotar = "INSERT INTO correos_de_anulacion (venta_id, enviado_en) VALUES ($1, now())"

	t.Run("solo se avisa de una venta anulada", func(t *testing.T) {
		quiereCodigo(t, ejecutar(t, pool, anotar, venta), codigoSinReferencia)
	})

	ejecutarSinError(t, pool, "INSERT INTO anulaciones (venta_id, motivo, hecho_por) VALUES ($1, 'no viaja', 'supervisor-1')", venta)

	t.Run("una anulación tiene un solo correo y se puede soltar para reintentarlo", func(t *testing.T) {
		ejecutarSinError(t, pool, anotar, venta)
		quiereCodigo(t, ejecutar(t, pool, anotar, venta), codigoRepetido)
		ejecutarSinError(t, pool, "DELETE FROM correos_de_anulacion WHERE venta_id = $1", venta)
	})
}
