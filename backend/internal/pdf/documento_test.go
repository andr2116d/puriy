package pdf_test

import (
	"bytes"
	"testing"

	"github.com/andr2116d/puriy/backend/internal/pdf"
)

func TestDocumento(t *testing.T) {
	pagina := func(valor string) pdf.Pagina {
		return pdf.Pagina{Textos: []pdf.Texto{{X: 50, Y: 790, Tamano: 10, Valor: valor}}}
	}
	documento := pdf.Documento(pagina("primera"), pagina("segunda"), pagina("tercera"))

	t.Run("lleva una pagina por cada una que recibe", func(t *testing.T) {
		if n := bytes.Count(documento, []byte("/Type /Page ")); n != 3 {
			t.Errorf("paginas = %d, quiere 3", n)
		}
		if !bytes.Contains(documento, []byte("/Count 3")) {
			t.Errorf("falta /Count 3:\n%s", documento)
		}
	})

	t.Run("cada pagina lleva su texto", func(t *testing.T) {
		for _, parte := range []string{"(primera) Tj", "(segunda) Tj", "(tercera) Tj"} {
			if !bytes.Contains(documento, []byte(parte)) {
				t.Errorf("falta %q", parte)
			}
		}
	})

	t.Run("el indice apunta al inicio de cada objeto", func(t *testing.T) {
		revisarIndice(t, documento)
	})

	t.Run("una sola pagina sale igual que con Escribir", func(t *testing.T) {
		p := pdf.Pagina{
			Textos:  []pdf.Texto{{X: 50, Y: 790, Negrita: true, Tamano: 16, Valor: "BOLETO"}},
			Cuadros: []pdf.Cuadro{{X: 400, Y: 600, Ancho: 4, Alto: 4}},
		}
		if !bytes.Equal(pdf.Documento(p), pdf.Escribir(p)) {
			t.Errorf("Documento de una pagina no coincide con Escribir")
		}
	})
}
