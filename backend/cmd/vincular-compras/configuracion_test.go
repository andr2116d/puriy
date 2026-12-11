package main

import (
	"maps"
	"strings"
	"testing"
)

func completas() map[string]string {
	return map[string]string{
		"BASE_DATOS_HOST":    "puriy-project-dev.proxy-abc.sa-east-1.rds.amazonaws.com",
		"BASE_DATOS_NOMBRE":  "puriy",
		"BASE_DATOS_USUARIO": "puriy_api",
		"BASE_DATOS_TLS":     "true",
		"LLAVE_HUELLA":       "alias/puriy-project-dev-datos-personales-huella",
	}
}

func TestLeerConfiguracion(t *testing.T) {
	t.Run("con todas las variables", func(t *testing.T) {
		config, err := leerConfiguracion(func(nombre string) string { return completas()[nombre] })
		if err != nil {
			t.Fatalf("leerConfiguracion() = %v", err)
		}
		if config.llaveHuella != "alias/puriy-project-dev-datos-personales-huella" || config.base.Usuario != "puriy_api" {
			t.Errorf("configuración = %+v", config)
		}
	})

	for _, falta := range []string{"LLAVE_HUELLA", "BASE_DATOS_HOST"} {
		t.Run("sin "+falta, func(t *testing.T) {
			variables := maps.Clone(completas())
			delete(variables, falta)
			if _, err := leerConfiguracion(func(nombre string) string { return variables[nombre] }); err == nil || !strings.Contains(err.Error(), falta) {
				t.Errorf("leerConfiguracion() = %v, quiere un error que nombre %s", err, falta)
			}
		})
	}
}
