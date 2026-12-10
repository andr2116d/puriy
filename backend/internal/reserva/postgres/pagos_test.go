package postgres_test

import (
	"errors"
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
