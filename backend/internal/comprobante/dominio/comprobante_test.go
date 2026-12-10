package dominio_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/andr2116d/puriy/backend/internal/comprobante/dominio"
)

func TestComprobante(t *testing.T) {
	comprobante := dominio.Comprobante{
		VentaID: "0190a1b2-0000-7000-8000-000000000001",
		Tipo:    dominio.Boleta,
		Serie:   "B001",
		Numero:  27,
		Items: []dominio.Item{
			{Descripcion: "Pasaje Lima - Trujillo, asiento 12", PrecioCentimos: 4500},
			{Descripcion: "Pasaje Lima - Trujillo, asiento 13", PrecioCentimos: 3800},
		},
	}

	t.Run("se nombra con su serie y su número", func(t *testing.T) {
		if codigo := comprobante.Codigo(); codigo != "B001-27" {
			t.Errorf("Codigo() = %q, quiere B001-27", codigo)
		}
	})

	t.Run("el total suma sus líneas sin IGV, porque el pasaje está exonerado", func(t *testing.T) {
		if total := comprobante.TotalCentimos(); total != 8300 {
			t.Errorf("TotalCentimos() = %d, quiere 8300", total)
		}
	})

	// CP05: los tres archivos van bajo la venta.
	t.Run("sus archivos van bajo la venta", func(t *testing.T) {
		quiere := dominio.Claves{
			PDF:        "ventas/0190a1b2-0000-7000-8000-000000000001/B001-27.pdf",
			XML:        "ventas/0190a1b2-0000-7000-8000-000000000001/B001-27.xml",
			Constancia: "ventas/0190a1b2-0000-7000-8000-000000000001/B001-27-constancia.xml",
		}
		if diff := cmp.Diff(quiere, comprobante.Claves()); diff != "" {
			t.Errorf("Claves() (-quiere +obtiene):\n%s", diff)
		}
	})
}
