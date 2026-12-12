package dominio_test

import (
	"bytes"
	"errors"
	"testing"
	"testing/iotest"

	"github.com/andr2116d/puriy/backend/internal/cuenta/dominio"
)

func TestNuevoCodigo(t *testing.T) {
	t.Run("tiene 6 dígitos, también si empieza con ceros", func(t *testing.T) {
		codigo, err := dominio.NuevoCodigo(bytes.NewReader([]byte{0, 0, 0, 7}))
		if err != nil || codigo != "000007" {
			t.Errorf("NuevoCodigo() = (%q, %v), quiere (\"000007\", nil)", codigo, err)
		}
	})

	t.Run("nunca pasa de 999999", func(t *testing.T) {
		codigo, err := dominio.NuevoCodigo(bytes.NewReader([]byte{0xff, 0xff, 0xff, 0xff}))
		if err != nil || len(codigo) != 6 {
			t.Errorf("NuevoCodigo() = (%q, %v), quiere 6 dígitos", codigo, err)
		}
	})

	t.Run("falla si no hay azar", func(t *testing.T) {
		if _, err := dominio.NuevoCodigo(iotest.ErrReader(errors.New("sin azar"))); err == nil {
			t.Error("NuevoCodigo() = nil, quiere un error")
		}
	})
}

func TestCodigoBienEscrito(t *testing.T) {
	pruebas := map[string]bool{"012345": true, "12345": false, "1234567": false, "12a456": false, "": false}
	for codigo, quiere := range pruebas {
		if obtenido := dominio.CodigoBienEscrito(codigo); obtenido != quiere {
			t.Errorf("CodigoBienEscrito(%q) = %v, quiere %v", codigo, obtenido, quiere)
		}
	}
}
