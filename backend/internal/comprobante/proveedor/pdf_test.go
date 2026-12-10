package proveedor_test

import (
	"bytes"
	"fmt"
	"regexp"
	"strconv"
	"testing"

	"github.com/andr2116d/puriy/backend/internal/comprobante/proveedor"
)

func TestPDF(t *testing.T) {
	casos := []struct {
		nombre string
		pdf    []byte
		quiere []string
	}{
		{"la boleta", proveedor.PDF(boleta(), ""), []string{
			"BOLETA DE VENTA ELECTR\xd3NICA", "B001-27", "Fecha de emisi\xf3n: 05/01/2027 10:30", "Cliente: DNI 45678912", "Ana Mar\xeda Quispe Rojas",
			"Pasaje Lima - Trujillo, asiento 12", "S/ 45.00", "Total: S/ 83.05", "Operaci\xf3n exonerada del IGV",
			"Reemplaza al boleto de viaje en papel.",
		}},
		{"la factura", proveedor.PDF(factura(), "Empresa de Prueba S.A.C."), []string{"FACTURA ELECTR\xd3NICA", "F001-27", "Cliente: RUC 20123456789", "Empresa de Prueba S.A.C."}},
		{"la nota de crédito", proveedor.PDF(nota(), ""), []string{"NOTA DE CR\xc9DITO ELECTR\xd3NICA", "B001-28", "Anula B001-27: Anulaci\xf3n de la operaci\xf3n"}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			if !bytes.HasPrefix(c.pdf, []byte("%PDF-1.4\n")) || !bytes.HasSuffix(c.pdf, []byte("%%EOF\n")) {
				t.Fatalf("no empieza ni termina como un PDF:\n%s", c.pdf)
			}
			for _, parte := range c.quiere {
				if !bytes.Contains(c.pdf, []byte("("+parte+")")) {
					t.Errorf("falta el texto %q", parte)
				}
			}
			revisarIndice(t, c.pdf)
		})
	}

	t.Run("escapa los paréntesis del texto", func(t *testing.T) {
		c := boleta()
		c.Cliente.Nombre = `Ana (Anita) \ Quispe`
		if pdf := proveedor.PDF(c, ""); !bytes.Contains(pdf, []byte(`(Ana \(Anita\) \\ Quispe)`)) {
			t.Error("el nombre no va escapado")
		}
	})
}

// revisarIndice comprueba que la tabla xref apunte justo al inicio de cada objeto, como lo lee un
// visor de PDF.
func revisarIndice(t *testing.T, pdf []byte) {
	t.Helper()
	inicio := regexp.MustCompile(`startxref\n(\d+)\n%%EOF\n$`).FindSubmatch(pdf)
	if inicio == nil {
		t.Fatal("falta startxref")
	}
	desde, _ := strconv.Atoi(string(inicio[1]))
	if !bytes.HasPrefix(pdf[desde:], []byte("xref\n")) {
		t.Fatalf("startxref apunta a %q", pdf[desde:min(desde+10, len(pdf))])
	}
	entradas := regexp.MustCompile(`(\d{10}) 00000 n `).FindAllSubmatch(pdf[desde:], -1)
	if len(entradas) == 0 {
		t.Fatal("la tabla xref está vacía")
	}
	for i, entrada := range entradas {
		posicion, _ := strconv.Atoi(string(entrada[1]))
		if objeto := fmt.Sprintf("%d 0 obj", i+1); !bytes.HasPrefix(pdf[posicion:], []byte(objeto)) {
			t.Errorf("la entrada %d apunta a %q, quiere %q", i+1, pdf[posicion:min(posicion+10, len(pdf))], objeto)
		}
	}
}
