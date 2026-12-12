package postgres_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

func TestEmbarcados(t *testing.T) {
	pool, repositorio, salida := conSalida(t)
	ana := conVenta(t, pool, repositorio, salida, "ana", 5, "chr_1")
	luis := conVenta(t, pool, repositorio, salida, "luis", 2, "chr_2")
	_ = conVenta(t, pool, repositorio, salida, "eva", 3, "chr_3")
	for _, embarque := range []struct {
		venta   string
		asiento int
	}{{ana, 5}, {luis, 2}} {
		if err := repositorio.Embarcar(t.Context(), salida, embarque.venta, embarque.asiento, "agente-1", ahora); err != nil {
			t.Fatalf("Embarcar() = %v", err)
		}
	}

	t.Run("lista solo a quienes subieron, en orden de asiento y con su tramo", func(t *testing.T) {
		embarcados, err := repositorio.Embarcados(t.Context(), salida)
		if err != nil {
			t.Fatalf("Embarcados() = %v", err)
		}
		quiere := []dominio.Embarcado{
			{Asiento: 2, Datos: []byte("cifrado"), Origen: "Lima", Destino: "Trujillo"},
			{Asiento: 5, Datos: []byte("cifrado"), Origen: "Lima", Destino: "Trujillo"},
		}
		if diferencia := cmp.Diff(quiere, embarcados); diferencia != "" {
			t.Errorf("Embarcados() (-quiere +salió):\n%s", diferencia)
		}
	})

	t.Run("una salida sin embarcados da una lista vacía", func(t *testing.T) {
		embarcados, err := repositorio.Embarcados(t.Context(), salida+1)
		if err != nil {
			t.Fatalf("Embarcados() = %v", err)
		}
		if len(embarcados) != 0 {
			t.Errorf("Embarcados() = %v, quiere vacía", embarcados)
		}
	})
}
