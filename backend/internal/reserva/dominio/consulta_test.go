package dominio_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

func TestConsultaNormalizada(t *testing.T) {
	consulta := dominio.Consulta{Codigo: " k7q2mp ", TipoDocumento: " dni", NumeroDocumento: "45678912 "}

	quiere := dominio.Consulta{Codigo: "K7Q2MP", TipoDocumento: "DNI", NumeroDocumento: "45678912"}
	if diff := cmp.Diff(quiere, consulta.Normalizada()); diff != "" {
		t.Errorf("Normalizada() (-quiere +obtenido):\n%s", diff)
	}
}

func TestConsultaValida(t *testing.T) {
	pruebas := []struct {
		nombre   string
		consulta dominio.Consulta
		quiere   bool
	}{
		{nombre: "código y DNI", consulta: dominio.Consulta{Codigo: "K7Q2MP", TipoDocumento: "DNI", NumeroDocumento: "45678912"}, quiere: true},
		{nombre: "código y pasaporte", consulta: dominio.Consulta{Codigo: "K7Q2MP", TipoDocumento: "PAS", NumeroDocumento: "AB12345"}, quiere: true},
		{nombre: "código de 5 caracteres", consulta: dominio.Consulta{Codigo: "K7Q2M", TipoDocumento: "DNI", NumeroDocumento: "45678912"}},
		{nombre: "código con un guion", consulta: dominio.Consulta{Codigo: "K7Q-MP", TipoDocumento: "DNI", NumeroDocumento: "45678912"}},
		{nombre: "sin código", consulta: dominio.Consulta{TipoDocumento: "DNI", NumeroDocumento: "45678912"}},
		{nombre: "DNI de 7 dígitos", consulta: dominio.Consulta{Codigo: "K7Q2MP", TipoDocumento: "DNI", NumeroDocumento: "4567891"}},
		{nombre: "tipo de documento desconocido", consulta: dominio.Consulta{Codigo: "K7Q2MP", TipoDocumento: "RUC", NumeroDocumento: "20123456789"}},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			if obtenido := p.consulta.Valida(); obtenido != p.quiere {
				t.Errorf("Valida() = %v, quiere %v", obtenido, p.quiere)
			}
		})
	}
}
