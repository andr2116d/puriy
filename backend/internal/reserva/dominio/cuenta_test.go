package dominio_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

func TestCuentaConfirmadaNormalizada(t *testing.T) {
	cuenta := dominio.CuentaConfirmada{UsuarioID: "sub-1", Correo: " Ana@Correo.test ", TipoDocumento: "dni ", NumeroDocumento: " 45678912"}

	quiere := dominio.CuentaConfirmada{UsuarioID: "sub-1", Correo: "ana@correo.test", TipoDocumento: "DNI", NumeroDocumento: "45678912"}
	if diff := cmp.Diff(quiere, cuenta.Normalizada()); diff != "" {
		t.Errorf("Normalizada() (-quiere +obtenido):\n%s", diff)
	}
}

func TestCuentaConfirmadaCompleta(t *testing.T) {
	completa := dominio.CuentaConfirmada{UsuarioID: "sub-1", Correo: "ana@correo.test", TipoDocumento: "DNI", NumeroDocumento: "45678912"}
	pruebas := []struct {
		nombre  string
		cambiar func(*dominio.CuentaConfirmada)
		quiere  bool
	}{
		{nombre: "con cuenta, correo y documento", cambiar: func(*dominio.CuentaConfirmada) {}, quiere: true},
		{nombre: "sin cuenta", cambiar: func(c *dominio.CuentaConfirmada) { c.UsuarioID = "" }},
		{nombre: "sin correo", cambiar: func(c *dominio.CuentaConfirmada) { c.Correo = "" }},
		{nombre: "con un documento mal escrito", cambiar: func(c *dominio.CuentaConfirmada) { c.NumeroDocumento = "123" }},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			cuenta := completa
			p.cambiar(&cuenta)
			if obtenido := cuenta.Completa(); obtenido != p.quiere {
				t.Errorf("Completa() = %v, quiere %v", obtenido, p.quiere)
			}
		})
	}
}

func TestTitulares(t *testing.T) {
	if obtenido := dominio.TitularDeCuenta("sub-1"); obtenido != "cuenta:sub-1" {
		t.Errorf("TitularDeCuenta(sub-1) = %q, quiere cuenta:sub-1", obtenido)
	}
	if obtenido := dominio.TitularDeNavegador("abc"); obtenido != dominio.PrefijoNavegador+"abc" {
		t.Errorf("TitularDeNavegador(abc) = %q, quiere %q", obtenido, dominio.PrefijoNavegador+"abc")
	}
}
