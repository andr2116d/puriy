package pdf_test

import (
	"bytes"
	"fmt"
	"regexp"
	"strconv"
	"testing"

	"github.com/andr2116d/puriy/backend/internal/pdf"
)

func TestEscribir(t *testing.T) {
	documento := pdf.Escribir(pdf.Pagina{
		Textos: []pdf.Texto{
			{X: 50, Y: 790, Negrita: true, Tamano: 16, Valor: "BOLETO DE VIAJE"},
			{X: 50, Y: 770, Tamano: 10, Valor: "Asunción"},
		},
		Cuadros: []pdf.Cuadro{{X: 400, Y: 600, Ancho: 4, Alto: 4}},
	})

	t.Run("empieza y termina como un PDF", func(t *testing.T) {
		if !bytes.HasPrefix(documento, []byte("%PDF-1.4\n")) || !bytes.HasSuffix(documento, []byte("%%EOF\n")) {
			t.Fatalf("no empieza ni termina como un PDF:\n%s", documento)
		}
	})

	t.Run("escribe cada texto con su letra, en WinAnsi", func(t *testing.T) {
		for _, parte := range []string{"/F2 16 Tf 50 790 Td (BOLETO DE VIAJE) Tj", "/F1 10 Tf 50 770 Td (Asunci\xf3n) Tj"} {
			if !bytes.Contains(documento, []byte(parte)) {
				t.Errorf("falta %q", parte)
			}
		}
	})

	t.Run("rellena cada cuadro en negro", func(t *testing.T) {
		if !bytes.Contains(documento, []byte("0 g 400 600 4 4 re f")) {
			t.Errorf("falta el cuadro relleno:\n%s", documento)
		}
	})

	t.Run("el índice apunta al inicio de cada objeto", func(t *testing.T) {
		revisarIndice(t, documento)
	})

	t.Run("escapa lo que PDF lee como fin de cadena y cambia lo que WinAnsi no tiene", func(t *testing.T) {
		escapado := pdf.Escribir(pdf.Pagina{Textos: []pdf.Texto{{Tamano: 10, Valor: `Ana (Anita) \ Quispe ✓`}}})
		if !bytes.Contains(escapado, []byte(`(Ana \(Anita\) \\ Quispe ?)`)) {
			t.Errorf("el texto no va escapado:\n%s", escapado)
		}
	})
}

// revisarIndice comprueba que la tabla xref apunte justo al inicio de cada objeto, como lo lee un
// visor de PDF.
func revisarIndice(t *testing.T, documento []byte) {
	t.Helper()
	inicio := regexp.MustCompile(`startxref\n(\d+)\n%%EOF\n$`).FindSubmatch(documento)
	if inicio == nil {
		t.Fatal("falta startxref")
	}
	desde, _ := strconv.Atoi(string(inicio[1]))
	if !bytes.HasPrefix(documento[desde:], []byte("xref\n")) {
		t.Fatalf("startxref apunta a %q", documento[desde:min(desde+10, len(documento))])
	}
	entradas := regexp.MustCompile(`(\d{10}) 00000 n `).FindAllSubmatch(documento[desde:], -1)
	if len(entradas) == 0 {
		t.Fatal("la tabla xref está vacía")
	}
	for i, entrada := range entradas {
		posicion, _ := strconv.Atoi(string(entrada[1]))
		if objeto := fmt.Sprintf("%d 0 obj", i+1); !bytes.HasPrefix(documento[posicion:], []byte(objeto)) {
			t.Errorf("la entrada %d apunta a %q, quiere %q", i+1, documento[posicion:min(posicion+10, len(documento))], objeto)
		}
	}
}
