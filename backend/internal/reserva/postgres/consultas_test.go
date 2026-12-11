package postgres_test

import (
	"errors"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/andr2116d/puriy/backend/internal/reserva/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
	"github.com/andr2116d/puriy/backend/internal/reserva/postgres"
)

var _ aplicacion.Ventas = (*postgres.Repositorio)(nil)

func TestCompraHecha(t *testing.T) {
	pool, repositorio, salida := conSalida(t)
	compra := conPasajero(t, repositorio, salida, "navegador:ana", 1, "dni-1", ahora)
	pago, _, err := repositorio.Iniciar(t.Context(), compra.ID, compra.Titular, ahora)
	if err != nil {
		t.Fatalf("Iniciar() = %v", err)
	}
	vendido, err := repositorio.Confirmar(t.Context(), pago, "chr_1", ahora)
	if err != nil {
		t.Fatalf("Confirmar() = %v", err)
	}
	documento := []byte("documento-navegador:ana")

	t.Run("encuentra la compra con el código y el documento de quien compró", func(t *testing.T) {
		obtenida, err := repositorio.CompraHecha(t.Context(), vendido.Codigo, documento)
		if err != nil {
			t.Fatalf("CompraHecha() = %v", err)
		}
		quiere := dominio.CompraHecha{
			Codigo: vendido.Codigo, Origen: "Lima", Destino: "Trujillo",
			SaleEn:   time.Date(2027, 1, 10, 20, 0, 0, 0, time.FixedZone("", -5*60*60)),
			Asientos: []int{1}, TotalCentimos: 4500,
		}
		if diff := cmp.Diff(quiere, obtenida, cmp.Comparer(func(a, b time.Time) bool { return a.Equal(b) })); diff != "" {
			t.Errorf("CompraHecha() (-quiere +obtenido):\n%s", diff)
		}
	})

	t.Run("con otro documento no la encuentra", func(t *testing.T) {
		if _, err := repositorio.CompraHecha(t.Context(), vendido.Codigo, []byte("documento-de-otra")); !errors.Is(err, dominio.ErrCompraNoEncontrada) {
			t.Errorf("CompraHecha() = %v, quiere %v", err, dominio.ErrCompraNoEncontrada)
		}
	})

	t.Run("con otro código no la encuentra", func(t *testing.T) {
		if _, err := repositorio.CompraHecha(t.Context(), "ZZZZZZ", documento); !errors.Is(err, dominio.ErrCompraNoEncontrada) {
			t.Errorf("CompraHecha() = %v, quiere %v", err, dominio.ErrCompraNoEncontrada)
		}
	})

	t.Run("una compra anulada se ve anulada y con sus asientos", func(t *testing.T) {
		var ventaID string
		if err := pool.QueryRow(t.Context(), "SELECT id FROM ventas WHERE codigo = $1", vendido.Codigo).Scan(&ventaID); err != nil {
			t.Fatalf("leer la venta: %v", err)
		}
		if _, err := repositorio.Anular(t.Context(), ventaID, "pedido del pasajero", "supervisor-1", ahora); err != nil {
			t.Fatalf("Anular() = %v", err)
		}

		obtenida, err := repositorio.CompraHecha(t.Context(), vendido.Codigo, documento)

		if err != nil || !obtenida.Anulada || !cmp.Equal(obtenida.Asientos, []int{1}) {
			t.Errorf("CompraHecha() = (%+v, %v), quiere anulada con el asiento 1", obtenida, err)
		}
	})
}
