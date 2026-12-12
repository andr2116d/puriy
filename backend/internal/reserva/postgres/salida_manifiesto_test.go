package postgres_test

import (
	"errors"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/andr2116d/puriy/backend/internal/manifiesto/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/reserva/postgres"
)

var _ aplicacion.Repositorio = (*postgres.Repositorio)(nil)

func TestSalidaDelManifiesto(t *testing.T) {
	_, repositorio, salida := conSalida(t)

	t.Run("lee la ruta y la hora de salida", func(t *testing.T) {
		leida, err := repositorio.Salida(t.Context(), salida)
		if err != nil {
			t.Fatalf("Salida() = %v", err)
		}
		quiere := aplicacion.Salida{Ruta: "Lima - Piura", SaleEn: time.Date(2027, 1, 10, 20, 0, 0, 0, time.FixedZone("Lima", -5*3600))}
		if diferencia := cmp.Diff(quiere, leida); diferencia != "" {
			t.Errorf("Salida() (-quiere +salió):\n%s", diferencia)
		}
	})

	t.Run("una salida que no existe se rechaza", func(t *testing.T) {
		if _, err := repositorio.Salida(t.Context(), salida+1); !errors.Is(err, aplicacion.ErrSalidaNoExiste) {
			t.Errorf("Salida() = %v, quiere %v", err, aplicacion.ErrSalidaNoExiste)
		}
	})
}
