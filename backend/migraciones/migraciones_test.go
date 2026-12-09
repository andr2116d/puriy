package migraciones_test

import (
	"errors"
	"testing"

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
	pool := basedatosprueba.NuevaBaseMigrada(t)

	t.Run("no repite el nombre", func(t *testing.T) {
		ejecutarSinError(t, pool, "INSERT INTO terminales (nombre, ciudad) VALUES ('Terminal Trujillo', 'Trujillo')")

		err := ejecutar(t, pool, "INSERT INTO terminales (nombre, ciudad) VALUES ('Terminal Trujillo', 'Trujillo')")
		quiereCodigo(t, err, codigoRepetido)
	})

	t.Run("no acepta un nombre vacío", func(t *testing.T) {
		err := ejecutar(t, pool, "INSERT INTO terminales (nombre, ciudad) VALUES ('', 'Piura')")
		quiereCodigo(t, err, codigoRestriccion)
	})
}

func TestRutas(t *testing.T) {
	pool := basedatosprueba.NuevaBaseMigrada(t)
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
	pool := basedatosprueba.NuevaBaseMigrada(t)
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

func quiereCodigo(t *testing.T, err error, codigo string) {
	t.Helper()
	var errPG *pgconn.PgError
	if !errors.As(err, &errPG) || errPG.Code != codigo {
		t.Errorf("error = %v, quiere el código %s de PostgreSQL", err, codigo)
	}
}
