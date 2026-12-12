package dominio_test

import (
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	boleto "github.com/andr2116d/puriy/backend/internal/boleto/dominio"
	"github.com/andr2116d/puriy/backend/internal/correo/dominio"
)

// Sale de Trujillo a las 20:00 de Lima del 13 de enero.
var sale = time.Date(2027, 1, 14, 1, 0, 0, 0, time.UTC)

func boletoDe(asiento int, nombres, documento string) boleto.Boleto {
	return boleto.Boleto{
		VentaID: "v1", Codigo: "ABC234", Asiento: asiento, Nombres: nombres, Apellidos: "Quispe",
		TipoDocumento: "DNI", NumeroDocumento: documento,
		Origen: "Trujillo", Destino: "Lima", Terminal: "Terminal Trujillo", Sale: sale,
	}
}

func TestDeLaVenta(t *testing.T) {
	boletos := []boleto.Boleto{boletoDe(15, "Luis", "87654321"), boletoDe(14, "Ana", "12345678")}
	comprobante := dominio.Comprobante{Tipo: "boleta", Codigo: "B001-23"}
	adjuntos := []dominio.Adjunto{{Nombre: "boleto-asiento-14.pdf", Tipo: "application/pdf", Contenido: []byte("%PDF")}}

	correo := dominio.DeLaVenta("ana@correo.pe", boletos, comprobante, adjuntos)

	t.Run("va solo a quien compró, con el viaje y la reserva en el asunto", func(t *testing.T) {
		if correo.Para != "ana@correo.pe" {
			t.Errorf("Para = %q, quiere ana@correo.pe", correo.Para)
		}
		if correo.Asunto != "Tus boletos de Puriy: Trujillo a Lima, reserva ABC234" {
			t.Errorf("Asunto = %q", correo.Asunto)
		}
	})

	t.Run("dice cuándo sale, desde dónde y a qué hora presentarse, en hora de Lima", func(t *testing.T) {
		for _, parte := range []string{"13/01/2027 a las 20:00", "Terminal Trujillo", "a las 19:30", "boleta B001-23"} {
			if !strings.Contains(correo.Texto, parte) {
				t.Errorf("Texto no dice %q:\n%s", parte, correo.Texto)
			}
		}
	})

	t.Run("lista a los pasajeros por asiento y solo deja ver los últimos 4 dígitos del documento", func(t *testing.T) {
		ana := strings.Index(correo.Texto, "Asiento 14: Ana Quispe, DNI ****5678")
		luis := strings.Index(correo.Texto, "Asiento 15: Luis Quispe, DNI ****4321")
		if ana < 0 || luis < 0 || ana > luis {
			t.Errorf("pasajeros fuera de orden o sin tapar el documento:\n%s", correo.Texto)
		}
		if strings.Contains(correo.Texto, "12345678") || strings.Contains(correo.Texto, "87654321") {
			t.Errorf("Texto muestra un documento entero:\n%s", correo.Texto)
		}
	})

	t.Run("lleva los adjuntos tal cual", func(t *testing.T) {
		if diff := cmp.Diff(adjuntos, correo.Adjuntos); diff != "" {
			t.Errorf("Adjuntos (-quiere +obtenido):\n%s", diff)
		}
	})
}

func TestNombresDeLosAdjuntos(t *testing.T) {
	if nombre := dominio.NombreDelBoleto(14); nombre != "boleto-asiento-14.pdf" {
		t.Errorf("NombreDelBoleto(14) = %q", nombre)
	}
	if nombre := dominio.NombreDelComprobante(dominio.Comprobante{Tipo: "factura", Codigo: "F001-7"}); nombre != "factura-F001-7.pdf" {
		t.Errorf("NombreDelComprobante() = %q", nombre)
	}
}
