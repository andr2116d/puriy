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

func TestArqueos(t *testing.T) {
	pool := basedatosprueba.Migrada(t).API
	caja, _ := abrirCaja(t, pool, "luis")
	const contar = "INSERT INTO arqueos (caja_id, medio, vendido_centimos, contado_centimos) VALUES ($1, $2, 30000, 30000)"
	ejecutarSinError(t, pool, contar, caja, "efectivo")

	t.Run("cada medio se cuenta una vez por caja", func(t *testing.T) {
		quiereCodigo(t, ejecutar(t, pool, contar, caja, "efectivo"), codigoRepetido)
	})

	t.Run("no acepta un medio desconocido", func(t *testing.T) {
		quiereCodigo(t, ejecutar(t, pool, contar, caja, "cheque"), codigoRestriccion)
	})

	t.Run("lo devuelto no puede ser menos que nada", func(t *testing.T) {
		const devolver = "INSERT INTO arqueos (caja_id, medio, vendido_centimos, devuelto_centimos, contado_centimos) VALUES ($1, 'yape', 0, $2, 0)"
		quiereCodigo(t, ejecutar(t, pool, devolver, caja, -1), codigoRestriccion)
	})

	t.Run("la API no corrige un arqueo", func(t *testing.T) {
		quiereCodigo(t, ejecutar(t, pool, "UPDATE arqueos SET contado_centimos = 0 WHERE caja_id = $1", caja), codigoSinPrivilegios)
		quiereCodigo(t, ejecutar(t, pool, "DELETE FROM arqueos WHERE caja_id = $1", caja), codigoSinPrivilegios)
	})
}

func TestCanalDeVenta(t *testing.T) {
	pool := basedatosprueba.Migrada(t).API
	caja, _ := abrirCaja(t, pool, "luis")
	ruta := insertarConID(t, pool, "INSERT INTO rutas (nombre) VALUES ('Lima - Tumbes') RETURNING id")
	bus := insertarConID(t, pool, "INSERT INTO buses (placa) VALUES ('ABC-123') RETURNING id")
	salida := insertarConID(t, pool, "INSERT INTO salidas (ruta_id, bus_id, sale_en, llega_en) VALUES ($1, $2, '2027-01-10 20:00-05', '2027-01-11 12:00-05') RETURNING id", ruta, bus)
	vender := func(codigo, canal string, caja any) error {
		var pago string
		err := pool.QueryRow(t.Context(), `INSERT INTO pagos (compra_id, titular, salida_id, origen, destino, monto_centimos, estado, detalle)
			VALUES (gen_random_uuid(), 'x', $1, 1, 2, 4500, 'aprobado', '{}') RETURNING id`, salida).Scan(&pago)
		if err != nil {
			t.Fatalf("pagar: %v", err)
		}
		return ejecutar(t, pool, `INSERT INTO ventas (codigo, pago_id, salida_id, origen, destino, titular, total_centimos, contacto, canal, caja_id)
			VALUES ($1, $2, $3, 1, 2, 'x', 4500, 'c', $4, $5)`, codigo, pago, salida, canal, caja)
	}

	t.Run("una venta de la web no tiene caja", func(t *testing.T) {
		if err := vender("AAAAAA", "web", nil); err != nil {
			t.Fatalf("vender en la web = %v", err)
		}
		quiereCodigo(t, vender("AAAAAB", "web", caja), codigoRestriccion)
	})

	t.Run("una venta de un agente siempre dice su caja", func(t *testing.T) {
		for i, canal := range []string{"terminal", "telefono"} {
			if err := vender("BBBBB"+string(rune('A'+i)), canal, caja); err != nil {
				t.Errorf("vender por %s = %v", canal, err)
			}
			quiereCodigo(t, vender("CCCCC"+string(rune('A'+i)), canal, nil), codigoRestriccion)
		}
	})

	t.Run("un pago sin medio es de la pasarela", func(t *testing.T) {
		var distintos int
		if err := pool.QueryRow(t.Context(), "SELECT count(*) FROM pagos WHERE medio <> 'en_linea'").Scan(&distintos); err != nil || distintos != 0 {
			t.Errorf("pagos con otro medio = %d, %v", distintos, err)
		}
	})
}

func TestEnlacesDePago(t *testing.T) {
	pool := basedatosprueba.Migrada(t).API
	caja, _ := abrirCaja(t, pool, "luis")
	const compra = "0192f0c1-2f5b-7c3a-9d52-0f6f0a4d1e11"
	const enlazar = "INSERT INTO enlaces_de_pago (compra_id, caja_id, monto_centimos, vence_en) VALUES ($1, $2, 4500, now())"
	ejecutarSinError(t, pool, enlazar, compra, caja)

	t.Run("una compra tiene un solo enlace", func(t *testing.T) {
		quiereCodigo(t, ejecutar(t, pool, enlazar, compra, caja), codigoRepetido)
	})

	t.Run("la API no pasa un enlace a otra caja", func(t *testing.T) {
		quiereCodigo(t, ejecutar(t, pool, "UPDATE enlaces_de_pago SET caja_id = $1 WHERE compra_id = $2", caja, compra), codigoSinPrivilegios)
	})
}

func TestDevolucionesEnCaja(t *testing.T) {
	pool := basedatosprueba.Migrada(t).API
	caja, _ := abrirCaja(t, pool, "luis")
	salida := insertarSalida(t, pool)
	venta := insertarVenta(t, pool, salida, "ABC234")
	const devolver = "INSERT INTO devoluciones_en_caja (venta_id, caja_id, monto_centimos) VALUES ($1, $2, $3)"

	t.Run("solo se devuelve una venta anulada", func(t *testing.T) {
		quiereCodigo(t, ejecutar(t, pool, devolver, venta, caja, 4500), codigoSinReferencia)
	})

	ejecutarSinError(t, pool, "INSERT INTO anulaciones (venta_id, motivo, hecho_por) VALUES ($1, 'no viaja', 'supervisor-1')", venta)

	t.Run("no se devuelve cero", func(t *testing.T) {
		quiereCodigo(t, ejecutar(t, pool, devolver, venta, caja, 0), codigoRestriccion)
	})

	t.Run("una venta se devuelve una sola vez", func(t *testing.T) {
		ejecutarSinError(t, pool, devolver, venta, caja, 4500)
		quiereCodigo(t, ejecutar(t, pool, devolver, venta, caja, 4500), codigoRepetido)
	})

	t.Run("la API no cambia lo que ya se devolvió", func(t *testing.T) {
		quiereCodigo(t, ejecutar(t, pool, "UPDATE devoluciones_en_caja SET monto_centimos = 1 WHERE venta_id = $1", venta), codigoSinPrivilegios)
		quiereCodigo(t, ejecutar(t, pool, "DELETE FROM devoluciones_en_caja WHERE venta_id = $1", venta), codigoSinPrivilegios)
	})
}
