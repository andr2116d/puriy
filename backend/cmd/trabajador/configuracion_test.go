package main

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestLeerConfiguracion(t *testing.T) {
	base := map[string]string{
		"BASE_DATOS_HOST":       "postgres",
		"BASE_DATOS_NOMBRE":     "puriy",
		"BASE_DATOS_USUARIO":    "puriy_api",
		"BASE_DATOS_CONTRASENA": "puriy_api",
		"BASE_DATOS_TLS":        "false",
	}
	con := func(temas string) func(string) string {
		valores := map[string]string{"TEMAS_EVENTOS": temas}
		for nombre, valor := range base {
			valores[nombre] = valor
		}
		return func(nombre string) string { return valores[nombre] }
	}

	t.Run("lee el tema de cada clase de evento y la base", func(t *testing.T) {
		config, err := leerConfiguracion(con(`{"ventas":"arn:aws:sns:sa-east-1:123456789012:puriy-project-dev-ventas.fifo"}`))
		if err != nil {
			t.Fatalf("leerConfiguracion() = %v, quiere nil", err)
		}
		if diff := cmp.Diff(map[string]string{"ventas": "arn:aws:sns:sa-east-1:123456789012:puriy-project-dev-ventas.fifo"}, config.temas); diff != "" {
			t.Errorf("temas (-quiere +obtenido):\n%s", diff)
		}
		if config.base.Host != "postgres" || config.base.Usuario != "puriy_api" {
			t.Errorf("base = %+v, quiere postgres como puriy_api", config.base)
		}
	})

	t.Run("acepta un entorno que todavía no tiene temas", func(t *testing.T) {
		config, err := leerConfiguracion(con(`{}`))
		if err != nil || len(config.temas) != 0 {
			t.Errorf("leerConfiguracion({}) = (%v, %v), quiere sin temas y sin error", config.temas, err)
		}
	})

	pruebas := []struct {
		nombre string
		temas  string
	}{
		{nombre: "sin TEMAS_EVENTOS", temas: ""},
		{nombre: "con TEMAS_EVENTOS que no es JSON", temas: "{"},
		{nombre: "con un tema que no es un ARN de SNS", temas: `{"ventas":"puriy-project-dev-ventas.fifo"}`},
		{nombre: "con un tema que no es FIFO", temas: `{"ventas":"arn:aws:sns:sa-east-1:123456789012:puriy-project-dev-ventas"}`},
	}
	for _, p := range pruebas {
		t.Run("falla "+p.nombre, func(t *testing.T) {
			if _, err := leerConfiguracion(con(p.temas)); err == nil {
				t.Errorf("leerConfiguracion(%q) = nil, quiere un error", p.temas)
			}
		})
	}

	t.Run("falla sin la base", func(t *testing.T) {
		variable := func(nombre string) string {
			if nombre == "TEMAS_EVENTOS" {
				return "{}"
			}
			return ""
		}
		if _, err := leerConfiguracion(variable); err == nil {
			t.Error("leerConfiguracion() sin BASE_DATOS_* = nil, quiere un error")
		}
	})
}
