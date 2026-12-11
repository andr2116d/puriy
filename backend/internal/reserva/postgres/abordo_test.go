package postgres_test

import (
	"errors"
	"sync"
	"testing"

	"github.com/andr2116d/puriy/backend/internal/reserva/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
	"github.com/andr2116d/puriy/backend/internal/reserva/postgres"
)

var (
	_ aplicacion.Embarques  = (*postgres.Repositorio)(nil)
	_ aplicacion.Embarcador = (*postgres.Repositorio)(nil)
)

func TestAbordo(t *testing.T) {
	pool, repositorio, salida := conSalida(t)
	venta := conVenta(t, pool, repositorio, salida, "ana", 1, "chr_1")
	subio := func(t *testing.T, id string) bool {
		t.Helper()
		abordo, err := repositorio.Abordo(t.Context(), id)
		if err != nil {
			t.Fatalf("Abordo(%q) = %v", id, err)
		}
		return abordo
	}

	t.Run("antes de escanear nadie ha embarcado", func(t *testing.T) {
		if subio(t, venta) {
			t.Error("Abordo() = true antes de escanear")
		}
	})

	t.Run("después de escanear, sí", func(t *testing.T) {
		if err := repositorio.Embarcar(t.Context(), salida, venta, 1, "agente-1", ahora); err != nil {
			t.Fatalf("Embarcar() = %v", err)
		}
		if !subio(t, venta) {
			t.Error("Abordo() = false después de escanear")
		}
	})

	t.Run("una venta que no existe o no es un uuid no tiene a nadie a bordo", func(t *testing.T) {
		for _, id := range []string{"00000000-0000-0000-0000-000000000000", "no-es-un-uuid"} {
			if subio(t, id) {
				t.Errorf("Abordo(%q) = true", id)
			}
		}
	})
}

func TestAnularUnBoletoQueEmbarco(t *testing.T) {
	pool, repositorio, salida := conSalida(t)
	venta := conVenta(t, pool, repositorio, salida, "ana", 1, "chr_1")
	if err := repositorio.Embarcar(t.Context(), salida, venta, 1, "agente-1", ahora); err != nil {
		t.Fatalf("Embarcar() = %v", err)
	}

	if _, err := repositorio.Anular(t.Context(), venta, "error de venta", "supervisor-1", ahora); !errors.Is(err, dominio.ErrYaEmbarco) {
		t.Fatalf("Anular() = %v, quiere %v", err, dominio.ErrYaEmbarco)
	}

	for sql, quiere := range map[string]int{
		"SELECT count(*) FROM asientos_vendidos WHERE venta_id = $1":                          1,
		"SELECT count(*) FROM anulaciones WHERE venta_id = $1":                                0,
		"SELECT count(*) FROM eventos WHERE tipo = 'VentaAnulada' AND datos->>'ventaId' = $1": 0,
	} {
		if n := contarDe(t, pool, sql, venta); n != quiere {
			t.Errorf("%s = %d, quiere %d", sql, n, quiere)
		}
	}
}

// Un boleto no puede quedar embarcado y anulado a la vez, gane quien gane la carrera.
func TestAnularYEmbarcarALaVez(t *testing.T) {
	pool, repositorio, salida := conSalida(t)
	var (
		wg     sync.WaitGroup
		ventas []string
	)
	for i, titular := range []string{"ana", "eva", "luis", "pia", "leo", "sol"} {
		venta := conVenta(t, pool, repositorio, salida, titular, i+1, "chr_"+titular)
		ventas = append(ventas, venta)
		wg.Go(func() {
			if _, err := repositorio.Anular(t.Context(), venta, "error de venta", "supervisor-1", ahora); err != nil && !errors.Is(err, dominio.ErrYaEmbarco) {
				t.Errorf("Anular() = %v", err)
			}
		})
		wg.Go(func() {
			if err := repositorio.Embarcar(t.Context(), salida, venta, i+1, "agente-1", ahora); err != nil && !errors.Is(err, dominio.ErrBoletoAnulado) {
				t.Errorf("Embarcar() = %v", err)
			}
		})
	}
	wg.Wait()

	for _, venta := range ventas {
		embarcada := contarDe(t, pool, "SELECT count(*) FROM embarques WHERE venta_id = $1", venta)
		anulada := contarDe(t, pool, "SELECT count(*) FROM anulaciones WHERE venta_id = $1", venta)
		if embarcada+anulada != 1 {
			t.Errorf("venta %s: embarcada = %d, anulada = %d; quiere solo una de las dos", venta, embarcada, anulada)
		}
	}
}
