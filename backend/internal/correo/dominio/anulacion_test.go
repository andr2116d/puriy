package dominio_test

import (
	"strings"
	"testing"

	caja "github.com/andr2116d/puriy/backend/internal/caja/dominio"
	"github.com/andr2116d/puriy/backend/internal/correo/dominio"
)

func TestDeLaAnulacion(t *testing.T) {
	anulada := dominio.Anulacion{
		Codigo: "K7Q2MP", Origen: "Trujillo", Destino: "Lima", Sale: sale, Asientos: []int{7, 8}, MontoCentimos: 90_05, Terminal: "Terminal Trujillo",
	}

	t.Run("dice qué viaje era y adjunta la nota de crédito", func(t *testing.T) {
		nota := dominio.Adjunto{Nombre: "nota_credito-B001-24.pdf"}
		correo := dominio.DeLaAnulacion("ana@correo.pe", anulada, []dominio.Adjunto{nota})

		if correo.Para != "ana@correo.pe" || correo.Asunto != "Anulamos tu viaje de Trujillo a Lima, reserva K7Q2MP" || len(correo.Adjuntos) != 1 {
			t.Errorf("DeLaAnulacion() = %+v", correo)
		}
		for _, parte := range []string{"Reserva: K7Q2MP", "Trujillo a Lima, el 13/01/2027 a las 20:00", "Asientos: 7, 8", "ya no sirven para viajar"} {
			if !strings.Contains(correo.Texto, parte) {
				t.Errorf("Texto no dice %q:\n%s", parte, correo.Texto)
			}
		}
	})

	t.Run("un solo asiento va en singular", func(t *testing.T) {
		una := anulada
		una.Asientos = []int{7}
		if correo := dominio.DeLaAnulacion("ana@correo.pe", una, nil); !strings.Contains(correo.Texto, "Asiento: 7\n") {
			t.Errorf("Texto = %s", correo.Texto)
		}
	})

	for _, p := range []struct {
		nombre   string
		medio    caja.Medio
		devuelto bool
		quiere   string
	}{
		{"cobrado en línea y ya devuelto", caja.EnLinea, true, "Devolvimos S/ 90.05 al medio con el que se pagó."},
		{"cobrado en línea y todavía pendiente", caja.EnLinea, false, "La devolución de S/ 90.05 está en proceso"},
		{"en efectivo dice en qué caja", caja.Efectivo, true, "S/ 90.05 es en efectivo, en la caja de Terminal Trujillo."},
		{"con el POS", caja.Tarjeta, false, "desde el POS de Terminal Trujillo."},
		{"con Yape en la terminal", caja.Yape, false, "es por Yape, desde Terminal Trujillo."},
	} {
		t.Run(p.nombre, func(t *testing.T) {
			caso := anulada
			caso.Medio, caso.Devuelto = p.medio, p.devuelto
			if correo := dominio.DeLaAnulacion("ana@correo.pe", caso, nil); !strings.Contains(correo.Texto, p.quiere) {
				t.Errorf("Texto no dice %q:\n%s", p.quiere, correo.Texto)
			}
		})
	}
}
