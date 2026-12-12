package conciliador

import (
	"testing"

	"github.com/andr2116d/puriy/backend/internal/reserva/pasarela"
)

func simulador(t *testing.T, consulta string) pasarela.Simulador {
	t.Helper()
	s, err := pasarela.NuevoSimulador(consulta)
	if err != nil {
		t.Fatalf("NuevoSimulador(%q) = %v", consulta, err)
	}
	return s
}

func variables(extra map[string]string) func(string) string {
	todas := map[string]string{
		"BASE_DATOS_HOST":    "puriy-project-dev.proxy-abc.sa-east-1.rds.amazonaws.com",
		"BASE_DATOS_NOMBRE":  "puriy",
		"BASE_DATOS_USUARIO": "puriy_api",
		"BASE_DATOS_TLS":     "true",
	}
	for nombre, valor := range extra {
		todas[nombre] = valor
	}
	return func(nombre string) string { return todas[nombre] }
}

func TestLeerConfiguracion(t *testing.T) {
	t.Run("sin respuesta elegida la pasarela aprueba", func(t *testing.T) {
		config, err := leerConfiguracion(variables(nil))
		if err != nil || config.base.Usuario != "puriy_api" || config.simulador != simulador(t, "") {
			t.Errorf("leerConfiguracion() = %+v, %v", config, err)
		}
	})

	t.Run("lee la respuesta de la pasarela simulada", func(t *testing.T) {
		config, err := leerConfiguracion(variables(map[string]string{"PASARELA_CONSULTA": "sin_cobro"}))
		if err != nil || config.simulador != simulador(t, "sin_cobro") {
			t.Errorf("leerConfiguracion() = %+v, %v; quiere sin_cobro", config, err)
		}
	})

	t.Run("rechaza una respuesta que la pasarela simulada no conoce", func(t *testing.T) {
		if _, err := leerConfiguracion(variables(map[string]string{"PASARELA_CONSULTA": "tal_vez"})); err == nil {
			t.Error("leerConfiguracion() = nil, quiere un error")
		}
	})

	t.Run("sin la base no arranca", func(t *testing.T) {
		if _, err := leerConfiguracion(func(string) string { return "" }); err == nil {
			t.Error("leerConfiguracion() = nil, quiere un error")
		}
	})
}
