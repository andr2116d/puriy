package postgres_test

import (
	"errors"
	"sync"
	"testing"

	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

func TestEmbarcar(t *testing.T) {
	pool, repositorio, salida := conSalida(t)
	venta := conVenta(t, pool, repositorio, salida, "ana", 1, "chr_1")
	const embarques = "SELECT count(*) FROM embarques WHERE venta_id = $1"

	t.Run("embarca el boleto y guarda quién lo hizo", func(t *testing.T) {
		if err := repositorio.Embarcar(t.Context(), salida, venta, 1, "agente-1", ahora); err != nil {
			t.Fatalf("Embarcar() = %v", err)
		}
		const sql = "SELECT count(*) FROM embarques WHERE venta_id = $1 AND asiento = 1 AND hecho_por = 'agente-1'"
		if n := contarDe(t, pool, sql, venta); n != 1 {
			t.Errorf("embarques = %d, quiere 1", n)
		}
	})

	t.Run("un boleto ya usado se rechaza y no se repite", func(t *testing.T) {
		if err := repositorio.Embarcar(t.Context(), salida, venta, 1, "agente-2", ahora); !errors.Is(err, dominio.ErrBoletoYaUsado) {
			t.Errorf("Embarcar() otra vez = %v, quiere %v", err, dominio.ErrBoletoYaUsado)
		}
		if n := contarDe(t, pool, embarques, venta); n != 1 {
			t.Errorf("embarques = %d, quiere 1", n)
		}
	})

	t.Run("un boleto de otra salida se rechaza", func(t *testing.T) {
		otra := conVenta(t, pool, repositorio, salida, "eva", 2, "chr_2")
		if err := repositorio.Embarcar(t.Context(), salida+1, otra, 2, "agente-1", ahora); !errors.Is(err, dominio.ErrOtraSalida) {
			t.Errorf("Embarcar() = %v, quiere %v", err, dominio.ErrOtraSalida)
		}
		if n := contarDe(t, pool, embarques, otra); n != 0 {
			t.Errorf("embarques = %d, quiere 0", n)
		}
	})

	t.Run("un boleto anulado se rechaza", func(t *testing.T) {
		anulada := conVenta(t, pool, repositorio, salida, "luis", 3, "chr_3")
		if _, err := repositorio.Anular(t.Context(), anulada, "no viaja", "supervisor-1", ahora); err != nil {
			t.Fatalf("Anular() = %v", err)
		}
		if err := repositorio.Embarcar(t.Context(), salida, anulada, 3, "agente-1", ahora); !errors.Is(err, dominio.ErrBoletoAnulado) {
			t.Errorf("Embarcar() = %v, quiere %v", err, dominio.ErrBoletoAnulado)
		}
		if n := contarDe(t, pool, embarques, anulada); n != 0 {
			t.Errorf("embarques = %d, quiere 0", n)
		}
	})

	t.Run("un boleto que no existe se rechaza", func(t *testing.T) {
		for _, inexistente := range []string{"00000000-0000-0000-0000-000000000000", "no-es-un-uuid"} {
			if err := repositorio.Embarcar(t.Context(), salida, inexistente, 1, "agente-1", ahora); !errors.Is(err, dominio.ErrBoletoNoExiste) {
				t.Errorf("Embarcar(%q) = %v, quiere %v", inexistente, err, dominio.ErrBoletoNoExiste)
			}
		}
	})

	t.Run("un asiento que no es de la venta se rechaza", func(t *testing.T) {
		if err := repositorio.Embarcar(t.Context(), salida, venta, 8, "agente-1", ahora); !errors.Is(err, dominio.ErrBoletoNoExiste) {
			t.Errorf("Embarcar() = %v, quiere %v", err, dominio.ErrBoletoNoExiste)
		}
	})

	t.Run("diez escaneos a la vez embarcan una sola vez", func(t *testing.T) {
		escaneada := conVenta(t, pool, repositorio, salida, "pia", 4, "chr_4")
		var (
			wg                 sync.WaitGroup
			mu                 sync.Mutex
			embarcados, usados int
		)
		for range 10 {
			wg.Go(func() {
				err := repositorio.Embarcar(t.Context(), salida, escaneada, 4, "agente-1", ahora)
				mu.Lock()
				defer mu.Unlock()
				switch {
				case err == nil:
					embarcados++
				case errors.Is(err, dominio.ErrBoletoYaUsado):
					usados++
				default:
					t.Errorf("Embarcar() = %v", err)
				}
			})
		}
		wg.Wait()
		if embarcados != 1 || usados != 9 {
			t.Errorf("embarcados = %d, usados = %d; quiere 1 y 9", embarcados, usados)
		}
		if n := contarDe(t, pool, embarques, escaneada); n != 1 {
			t.Errorf("embarques = %d, quiere 1", n)
		}
	})
}
