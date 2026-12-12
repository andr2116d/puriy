package postgres_test

import (
	"errors"
	"sync"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/andr2116d/puriy/backend/internal/reserva/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
	"github.com/andr2116d/puriy/backend/internal/reserva/postgres"
)

var (
	_ aplicacion.Anulador     = (*postgres.Repositorio)(nil)
	_ aplicacion.Devoluciones = (*postgres.Repositorio)(nil)
)

// conVenta deja una venta de un asiento, cobrada con el cargo dado (vacío si fue en efectivo), y
// devuelve su id.
func conVenta(t *testing.T, pool *pgxpool.Pool, r *postgres.Repositorio, salida int64, titular string, asiento int, cargo string) string {
	t.Helper()
	compra := conPasajero(t, r, salida, titular, asiento, "dni-"+titular, ahora)
	pago, _, err := r.Iniciar(t.Context(), compra.ID, titular, ahora)
	if err != nil {
		t.Fatalf("Iniciar() = %v", err)
	}
	vendido, err := r.Confirmar(t.Context(), pago, cargo, ahora)
	if err != nil {
		t.Fatalf("Confirmar() = %v", err)
	}
	var id string
	if err := pool.QueryRow(t.Context(), "SELECT id FROM ventas WHERE codigo = $1", vendido.Codigo).Scan(&id); err != nil {
		t.Fatalf("leer la venta: %v", err)
	}
	return id
}

// contarDe cuenta las filas de una consulta que recibe el id de la venta como $1.
func contarDe(t *testing.T, pool *pgxpool.Pool, sql, venta string) (n int) {
	t.Helper()
	if err := pool.QueryRow(t.Context(), sql, venta).Scan(&n); err != nil {
		t.Fatalf("QueryRow(%q) = %v", sql, err)
	}
	return n
}

func estadoDelPago(t *testing.T, pool *pgxpool.Pool, venta string) (estado string) {
	t.Helper()
	err := pool.QueryRow(t.Context(), "SELECT p.estado FROM pagos p JOIN ventas v ON v.pago_id = p.id WHERE v.id = $1", venta).Scan(&estado)
	if err != nil {
		t.Fatalf("leer el pago: %v", err)
	}
	return estado
}

func TestAnularVenta(t *testing.T) {
	pool, repositorio, salida := conSalida(t)
	venta := conVenta(t, pool, repositorio, salida, "ana", 1, "chr_1")

	cargo, err := repositorio.Anular(t.Context(), venta, "el pasajero no viaja", "supervisor-1", ahora)
	if err != nil || cargo != "chr_1" {
		t.Fatalf("Anular() = (%q, %v), quiere el cargo chr_1", cargo, err)
	}

	t.Run("guarda quién anuló y por qué", func(t *testing.T) {
		const sql = "SELECT count(*) FROM anulaciones WHERE venta_id = $1 AND motivo = 'el pasajero no viaja' AND hecho_por = 'supervisor-1'"
		if n := contarDe(t, pool, sql, venta); n != 1 {
			t.Errorf("anulaciones = %d, quiere 1", n)
		}
	})

	t.Run("libera el asiento, avisa al mapa y guarda su copia", func(t *testing.T) {
		for sql, quiere := range map[string]int{
			"SELECT count(*) FROM asientos_vendidos WHERE venta_id = $1":                                                  0,
			"SELECT count(*) FROM asientos_anulados WHERE venta_id = $1 AND precio_centimos = 4500 AND datos IS NOT NULL": 1,
		} {
			if n := contarDe(t, pool, sql, venta); n != quiere {
				t.Errorf("%s = %d, quiere %d", sql, n, quiere)
			}
		}
		if n := contar(t, pool, "SELECT count(*) FROM eventos WHERE tipo = 'AsientoLiberado'"); n != 1 {
			t.Errorf("avisos de asiento liberado = %d, quiere 1", n)
		}
	})

	t.Run("deja VentaAnulada con el motivo para la nota de crédito", func(t *testing.T) {
		var motivo string
		err := pool.QueryRow(t.Context(), "SELECT datos->>'motivo' FROM eventos WHERE tipo = 'VentaAnulada' AND datos->>'ventaId' = $1", venta).Scan(&motivo)
		if err != nil || motivo != "el pasajero no viaja" {
			t.Errorf("VentaAnulada = (%q, %v), quiere el motivo", motivo, err)
		}
	})

	t.Run("el asiento liberado se puede volver a apartar", func(t *testing.T) {
		if _, err := apartar(t, repositorio, aplicacion.Pedido{SalidaID: salida, Tramo: limaTrujillo, Titular: "luis", Asiento: 1}, ahora); err != nil {
			t.Errorf("Apartar() del asiento liberado = %v", err)
		}
	})

	t.Run("anular otra vez falla y no repite nada", func(t *testing.T) {
		if _, err := repositorio.Anular(t.Context(), venta, "otro intento", "supervisor-2", ahora); !errors.Is(err, dominio.ErrVentaAnulada) {
			t.Errorf("Anular() otra vez = %v, quiere %v", err, dominio.ErrVentaAnulada)
		}
		const eventosDeLaVenta = "SELECT count(*) FROM eventos WHERE tipo = 'VentaAnulada' AND datos->>'ventaId' = $1"
		if n := contarDe(t, pool, "SELECT count(*) FROM anulaciones WHERE venta_id = $1", venta); n != 1 {
			t.Errorf("anulaciones = %d, quiere 1", n)
		}
		if n := contarDe(t, pool, eventosDeLaVenta, venta); n != 1 {
			t.Errorf("VentaAnulada = %d, quiere 1", n)
		}
	})

	t.Run("diez anulaciones a la vez dejan una sola", func(t *testing.T) {
		otra := conVenta(t, pool, repositorio, salida, "eva", 2, "chr_2")
		var (
			wg                  sync.WaitGroup
			mu                  sync.Mutex
			anuladas, repetidas int
		)
		for range 10 {
			wg.Go(func() {
				_, err := repositorio.Anular(t.Context(), otra, "error de venta", "supervisor-1", ahora)
				mu.Lock()
				defer mu.Unlock()
				switch {
				case err == nil:
					anuladas++
				case errors.Is(err, dominio.ErrVentaAnulada):
					repetidas++
				default:
					t.Errorf("Anular() = %v", err)
				}
			})
		}
		wg.Wait()
		if anuladas != 1 || repetidas != 9 {
			t.Errorf("anuladas = %d, repetidas = %d; quiere 1 y 9", anuladas, repetidas)
		}
		const eventosDeLaVenta = "SELECT count(*) FROM eventos WHERE tipo = 'VentaAnulada' AND datos->>'ventaId' = $1"
		if n := contarDe(t, pool, eventosDeLaVenta, otra); n != 1 {
			t.Errorf("VentaAnulada = %d, quiere 1", n)
		}
	})

	t.Run("una venta que no existe no se anula", func(t *testing.T) {
		if _, err := repositorio.Anular(t.Context(), "venta-que-no-existe", "motivo", "supervisor-1", ahora); !errors.Is(err, dominio.ErrVentaNoExiste) {
			t.Errorf("Anular() = %v, quiere %v", err, dominio.ErrVentaNoExiste)
		}
	})

	t.Run("sin responsable no se anula nada", func(t *testing.T) {
		sin := conVenta(t, pool, repositorio, salida, "leo", 3, "chr_3")
		if _, err := repositorio.Anular(t.Context(), sin, "motivo", "", ahora); err == nil {
			t.Fatal("Anular() sin responsable = nil")
		}
		for sql, quiere := range map[string]int{
			"SELECT count(*) FROM asientos_vendidos WHERE venta_id = $1":                          1,
			"SELECT count(*) FROM anulaciones WHERE venta_id = $1":                                0,
			"SELECT count(*) FROM eventos WHERE tipo = 'VentaAnulada' AND datos->>'ventaId' = $1": 0,
		} {
			if n := contarDe(t, pool, sql, sin); n != quiere {
				t.Errorf("%s = %d, quiere %d", sql, n, quiere)
			}
		}
	})

	t.Run("lo pagado en efectivo no tiene cargo que devolver", func(t *testing.T) {
		efectivo := conVenta(t, pool, repositorio, salida, "sol", 4, "")
		cargo, err := repositorio.Anular(t.Context(), efectivo, "no viaja", "supervisor-1", ahora)
		if err != nil || cargo != "" {
			t.Errorf("Anular() = (%q, %v), quiere cargo vacío", cargo, err)
		}
	})

	t.Run("anotar la devolución deja el pago como devuelto, solo si la venta está anulada", func(t *testing.T) {
		if estado := estadoDelPago(t, pool, venta); estado != "aprobado" {
			t.Fatalf("pago antes de devolver = %q, quiere aprobado", estado)
		}
		if err := repositorio.Devuelta(t.Context(), venta); err != nil {
			t.Fatalf("Devuelta() = %v", err)
		}
		if estado := estadoDelPago(t, pool, venta); estado != "devuelto" {
			t.Errorf("pago después de devolver = %q, quiere devuelto", estado)
		}
		viva := conVenta(t, pool, repositorio, salida, "mia", 5, "chr_5")
		if err := repositorio.Devuelta(t.Context(), viva); err != nil {
			t.Fatalf("Devuelta() de una venta vigente = %v", err)
		}
		if estado := estadoDelPago(t, pool, viva); estado != "aprobado" {
			t.Errorf("pago de una venta vigente = %q, quiere aprobado", estado)
		}
	})
}

func TestDevolucionesPendientes(t *testing.T) {
	pool, repositorio, salida := conSalida(t)
	anular := func(venta string) {
		t.Helper()
		if _, err := repositorio.Anular(t.Context(), venta, "no viaja", "supervisor-1", ahora); err != nil {
			t.Fatalf("Anular() = %v", err)
		}
	}
	primera := conVenta(t, pool, repositorio, salida, "ana", 1, "chr_1")
	anular(primera)
	segunda := conVenta(t, pool, repositorio, salida, "beto", 2, "chr_2")
	anular(segunda)
	conVenta(t, pool, repositorio, salida, "caro", 3, "chr_3")
	anular(conVenta(t, pool, repositorio, salida, "dani", 4, ""))
	devuelta := conVenta(t, pool, repositorio, salida, "eli", 5, "chr_5")
	anular(devuelta)
	if err := repositorio.Devuelta(t.Context(), devuelta); err != nil {
		t.Fatalf("Devuelta() = %v", err)
	}

	pendientes, err := repositorio.DevolucionesPendientes(t.Context())
	if err != nil {
		t.Fatalf("DevolucionesPendientes() = %v", err)
	}
	quiere := []dominio.CobroPorDevolver{{VentaID: primera, CargoID: "chr_1"}, {VentaID: segunda, CargoID: "chr_2"}}
	if diff := cmp.Diff(quiere, pendientes); diff != "" {
		t.Errorf("DevolucionesPendientes() (-quiere +obtenido):\n%s", diff)
	}
}
