package migraciones_test

import (
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/andr2116d/puriy/backend/internal/basedatos/basedatosprueba"
)

// abrirCaja deja una caja abierta en la terminal de Trujillo.
func abrirCaja(t *testing.T, pool *pgxpool.Pool, agente string) (caja string, terminal int64) {
	t.Helper()
	terminal = insertarConID(t, pool, "INSERT INTO terminales (nombre, ciudad) VALUES ('Terminal Trujillo', 'Trujillo') RETURNING id")
	err := pool.QueryRow(t.Context(), "INSERT INTO cajas (agente, terminal_id, inicial_centimos) VALUES ($1, $2, 10000) RETURNING id", agente, terminal).Scan(&caja)
	if err != nil {
		t.Fatalf("abrir la caja: %v", err)
	}
	return caja, terminal
}

func TestCajas(t *testing.T) {
	pool := basedatosprueba.Migrada(t).API
	caja, terminal := abrirCaja(t, pool, "luis")
	const abrir = "INSERT INTO cajas (agente, terminal_id, inicial_centimos) VALUES ($1, $2, $3)"

	t.Run("un agente no tiene dos cajas abiertas", func(t *testing.T) {
		quiereCodigo(t, ejecutar(t, pool, abrir, "luis", terminal, 0), codigoRepetido)
	})

	t.Run("otro agente abre la suya en la misma terminal", func(t *testing.T) {
		ejecutarSinError(t, pool, abrir, "rosa", terminal, 0)
	})

	t.Run("no empieza con menos que nada", func(t *testing.T) {
		quiereCodigo(t, ejecutar(t, pool, abrir, "eva", terminal, -1), codigoRestriccion)
	})

	t.Run("la API no cambia quién vendió ni con cuánto empezó", func(t *testing.T) {
		quiereCodigo(t, ejecutar(t, pool, "UPDATE cajas SET agente = 'otro' WHERE id = $1", caja), codigoSinPrivilegios)
		quiereCodigo(t, ejecutar(t, pool, "UPDATE cajas SET inicial_centimos = 0 WHERE id = $1", caja), codigoSinPrivilegios)
		quiereCodigo(t, ejecutar(t, pool, "DELETE FROM cajas WHERE id = $1", caja), codigoSinPrivilegios)
	})

	t.Run("cerrada la primera, el agente abre otra", func(t *testing.T) {
		ejecutarSinError(t, pool, "UPDATE cajas SET cerrada_en = now() WHERE id = $1", caja)
		ejecutarSinError(t, pool, abrir, "luis", terminal, 0)
	})
}
