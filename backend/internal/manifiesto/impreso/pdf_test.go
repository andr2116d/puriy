package impreso_test

import (
	"bytes"
	"fmt"
	"testing"
	"time"

	manifiesto "github.com/andr2116d/puriy/backend/internal/manifiesto/dominio"
	"github.com/andr2116d/puriy/backend/internal/manifiesto/impreso"
)

// A las 01:00 UTC del 11 de enero son las 20:00 del 10 en Lima.
var saleEn = time.Date(2027, 1, 11, 1, 0, 0, 0, time.UTC)

func contiene(t *testing.T, pdf []byte, partes ...string) {
	t.Helper()
	if !bytes.HasPrefix(pdf, []byte("%PDF-1.4\n")) || !bytes.HasSuffix(pdf, []byte("%%EOF\n")) {
		t.Fatalf("no empieza ni termina como un PDF:\n%s", pdf)
	}
	for _, parte := range partes {
		if !bytes.Contains(pdf, []byte("("+parte+")")) {
			t.Errorf("falta el texto %q", parte)
		}
	}
}

func TestPDF(t *testing.T) {
	t.Run("lleva la salida, la hora de Lima y una fila por pasajero", func(t *testing.T) {
		m := manifiesto.Nuevo(7, "Lima - Piura", saleEn, []manifiesto.Fila{
			{Asiento: 2, Nombre: "Quispe Rojas, Ana", Documento: "DNI 12345678", Tramo: "Lima - Trujillo"},
			{Asiento: 5, Nombre: "Paz Soto, Luis", Documento: "DNI 87654321", Tramo: "Lima - Trujillo"},
		})

		contiene(t, impreso.PDF(m),
			"MANIFIESTO DE EMBARQUE", "Salida 7: Lima - Piura", `Sale: 10/01/2027 20:00 \(hora de Lima\)`, "Embarcados: 2",
			"P\xe1gina 1 de 1", "Quispe Rojas, Ana", "DNI 12345678", "Paz Soto, Luis", "DNI 87654321", "Lima - Trujillo",
		)
	})

	t.Run("una salida sin embarcados da un manifiesto de una página que lo dice", func(t *testing.T) {
		m := manifiesto.Nuevo(7, "Lima - Piura", saleEn, nil)

		pdf := impreso.PDF(m)

		contiene(t, pdf, "Embarcados: 0", "P\xe1gina 1 de 1", "Nadie embarc\xf3 en esta salida.")
		if !bytes.Contains(pdf, []byte("/Count 1")) {
			t.Error("se esperaba una sola página")
		}
	})

	t.Run("pasa a otra página cuando las filas no caben", func(t *testing.T) {
		var filas []manifiesto.Fila
		for asiento := 1; asiento <= 80; asiento++ {
			filas = append(filas, manifiesto.Fila{Asiento: asiento, Nombre: fmt.Sprintf("Pasajero %d", asiento), Documento: "DNI 1", Tramo: "Lima - Piura"})
		}

		pdf := impreso.PDF(manifiesto.Nuevo(7, "Lima - Piura", saleEn, filas))

		contiene(t, pdf, "P\xe1gina 1 de 3", "P\xe1gina 3 de 3", "Pasajero 1", "Pasajero 38", "Pasajero 39", "Pasajero 80")
		if !bytes.Contains(pdf, []byte("/Count 3")) {
			t.Error("se esperaban 3 páginas para 80 pasajeros")
		}
	})
}
