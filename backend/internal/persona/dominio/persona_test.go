package dominio_test

import (
	"testing"

	"github.com/andr2116d/puriy/backend/internal/persona/dominio"
)

func TestDocumentoValido(t *testing.T) {
	pruebas := []struct {
		tipo, numero string
		quiere       bool
	}{
		{tipo: "DNI", numero: "45678912", quiere: true},
		{tipo: "DNI", numero: "4567891A"},
		{tipo: "DNI", numero: "4567"},
		{tipo: "CE", numero: "AB1234567", quiere: true},
		{tipo: "CE", numero: "AB123456"},
		{tipo: "CE", numero: "AB12345678901"},
		{tipo: "PAS", numero: "X12345", quiere: true},
		{tipo: "PAS", numero: "X1234"},
		{tipo: "RUC", numero: "20123456789"},
	}
	for _, p := range pruebas {
		if obtenido := dominio.DocumentoValido(p.tipo, p.numero); obtenido != p.quiere {
			t.Errorf("DocumentoValido(%q, %q) = %v, quiere %v", p.tipo, p.numero, obtenido, p.quiere)
		}
	}
}

func TestCelularValido(t *testing.T) {
	pruebas := map[string]bool{"987654321": true, "044123456": false, "98765432": false, "9876543210": false}
	for celular, quiere := range pruebas {
		if obtenido := dominio.CelularValido(celular); obtenido != quiere {
			t.Errorf("CelularValido(%q) = %v, quiere %v", celular, obtenido, quiere)
		}
	}
}

func TestCorreoValido(t *testing.T) {
	pruebas := map[string]bool{"ana@correo.pe": true, "Ana <ana@correo.pe>": false, "ana": false, "": false}
	for correo, quiere := range pruebas {
		if obtenido := dominio.CorreoValido(correo); obtenido != quiere {
			t.Errorf("CorreoValido(%q) = %v, quiere %v", correo, obtenido, quiere)
		}
	}
}
