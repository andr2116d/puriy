package postgres_test

import (
	"errors"
	"regexp"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/andr2116d/puriy/backend/internal/reserva/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
	"github.com/andr2116d/puriy/backend/internal/reserva/postgres"
)

// conPasajero deja una compra con un asiento apartado y sus datos guardados.
func conPasajero(t *testing.T, r *postgres.Repositorio, salida int64, titular string, asiento int, huella string, en time.Time) dominio.Compra {
	t.Helper()
	compra, err := apartar(t, r, aplicacion.Pedido{SalidaID: salida, Tramo: limaTrujillo, Titular: titular, Asiento: asiento}, en)
	if err != nil {
		t.Fatalf("Apartar() = %v", err)
	}
	datos := aplicacion.ViajerosProtegidos{
		Pasajeros: []aplicacion.PasajeroProtegido{{Asiento: asiento, Huella: []byte(huella), Datos: []byte("cifrado")}},
		Contacto:  []byte("contacto cifrado"),
	}
	if err := r.GuardarViajeros(t.Context(), compra, datos, en); err != nil {
		t.Fatalf("GuardarViajeros() = %v", err)
	}
	return compra
}

func contar(t *testing.T, pool *pgxpool.Pool, sql string) (n int) {
	t.Helper()
	if err := pool.QueryRow(t.Context(), sql).Scan(&n); err != nil {
		t.Fatalf("QueryRow(%q) = %v", sql, err)
	}
	return n
}

func TestIniciarPago(t *testing.T) {
	pool, repositorio, salida := conSalida(t)
	compra := conPasajero(t, repositorio, salida, "ana", 1, "dni-1", ahora)

	t.Run("sin datos de pasajeros no se cobra", func(t *testing.T) {
		sin, err := apartar(t, repositorio, aplicacion.Pedido{SalidaID: salida, Tramo: limaTrujillo, Titular: "luis", Asiento: 2}, ahora)
		if err != nil {
			t.Fatalf("Apartar() = %v", err)
		}
		if _, _, err := repositorio.Iniciar(t.Context(), sin.ID, "luis", ahora); !errors.Is(err, dominio.ErrFaltanDatos) {
			t.Errorf("Iniciar() sin datos = %v, quiere %v", err, dominio.ErrFaltanDatos)
		}
	})

	t.Run("no se cobra una compra vencida ni ajena", func(t *testing.T) {
		if _, _, err := repositorio.Iniciar(t.Context(), compra.ID, "ana", ahora.Add(11*time.Minute)); !errors.Is(err, dominio.ErrCompraVencida) {
			t.Errorf("Iniciar() vencida = %v, quiere %v", err, dominio.ErrCompraVencida)
		}
		if _, _, err := repositorio.Iniciar(t.Context(), compra.ID, "eva", ahora); !errors.Is(err, dominio.ErrCompraNoExiste) {
			t.Errorf("Iniciar() ajena = %v, quiere %v", err, dominio.ErrCompraNoExiste)
		}
	})

	t.Run("dos pedidos a la vez anotan un solo cobro", func(t *testing.T) {
		var (
			wg     sync.WaitGroup
			mu     sync.Mutex
			nuevos int
		)
		for range 10 {
			wg.Go(func() {
				pago, nuevo, err := repositorio.Iniciar(t.Context(), compra.ID, "ana", ahora)
				mu.Lock()
				defer mu.Unlock()
				if err != nil || pago.MontoCentimos != 4500 {
					t.Errorf("Iniciar() = (%+v, %v)", pago, err)
				}
				if nuevo {
					nuevos++
				}
			})
		}
		wg.Wait()
		if nuevos != 1 {
			t.Errorf("cobros nuevos = %d, quiere 1", nuevos)
		}
	})

	t.Run("con un cobro en marcha no se tocan los asientos", func(t *testing.T) {
		if err := repositorio.Soltar(t.Context(), compra.ID, "ana", 1); !errors.Is(err, dominio.ErrPagoEnCurso) {
			t.Errorf("Soltar() = %v, quiere %v", err, dominio.ErrPagoEnCurso)
		}
		if n := contar(t, pool, "SELECT count(*) FROM apartados WHERE asiento = 1"); n != 1 {
			t.Errorf("apartados del asiento 1 = %d, quiere 1", n)
		}
	})
}

func TestConfirmarVenta(t *testing.T) {
	pool, repositorio, salida := conSalida(t)
	iniciar := func(compra dominio.Compra) dominio.Pago {
		t.Helper()
		pago, _, err := repositorio.Iniciar(t.Context(), compra.ID, compra.Titular, ahora)
		if err != nil {
			t.Fatalf("Iniciar() = %v", err)
		}
		return pago
	}
	compra := conPasajero(t, repositorio, salida, "ana", 1, "dni-1", ahora)

	vendido, err := repositorio.Confirmar(t.Context(), iniciar(compra), "chr_1", ahora)
	if err != nil {
		t.Fatalf("Confirmar() = %v", err)
	}

	t.Run("vende, guarda la venta y el evento, y borra los apartados", func(t *testing.T) {
		if vendido.Estado != dominio.Aprobado || !regexp.MustCompile(`^[A-Z0-9]{6}$`).MatchString(vendido.Codigo) {
			t.Errorf("Confirmar() = %q %q", vendido.Estado, vendido.Codigo)
		}
		for sql, quiere := range map[string]int{
			"SELECT count(*) FROM asientos_vendidos WHERE venta_id IS NOT NULL AND precio_centimos = 4500 AND huella IS NOT NULL": 1,
			"SELECT count(*) FROM ventas":    1,
			"SELECT count(*) FROM apartados": 0,
			"SELECT count(*) FROM eventos WHERE tipo = 'VentaConfirmada' AND datos->>'codigo' IS NOT NULL": 1,
			"SELECT count(*) FROM eventos WHERE tipo = 'AsientoVendido'":                                   1,
		} {
			if n := contar(t, pool, sql); n != quiere {
				t.Errorf("%s = %d, quiere %d", sql, n, quiere)
			}
		}
	})

	t.Run("quien compró vuelve a ver su código", func(t *testing.T) {
		pago, nuevo, err := repositorio.Iniciar(t.Context(), compra.ID, "ana", ahora)
		if err != nil || nuevo || pago.Codigo != vendido.Codigo {
			t.Errorf("Iniciar() otra vez = (%q, %v, %v), quiere el mismo código", pago.Codigo, nuevo, err)
		}
	})

	t.Run("el documento ya vendido no viaja otra vez en ese tramo", func(t *testing.T) {
		otra, err := apartar(t, repositorio, aplicacion.Pedido{SalidaID: salida, Tramo: limaTrujillo, Titular: "eva", Asiento: 2}, ahora)
		if err != nil {
			t.Fatalf("Apartar() = %v", err)
		}
		err = repositorio.GuardarViajeros(t.Context(), otra, aplicacion.ViajerosProtegidos{
			Pasajeros: []aplicacion.PasajeroProtegido{{Asiento: 2, Huella: []byte("dni-1"), Datos: []byte("x")}}, Contacto: []byte("x"),
		}, ahora)
		if !errors.Is(err, dominio.ErrDocumentoRepetido) {
			t.Errorf("GuardarViajeros() = %v, quiere %v", err, dominio.ErrDocumentoRepetido)
		}
	})

}
