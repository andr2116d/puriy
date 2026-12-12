package main

import (
	"strings"
	"testing"
)

func variables(extra map[string]string) func(string) string {
	todas := map[string]string{
		"BASE_DATOS_HOST":        "puriy-project-dev.proxy-abc.sa-east-1.rds.amazonaws.com",
		"BASE_DATOS_NOMBRE":      "puriy",
		"BASE_DATOS_USUARIO":     "puriy_api",
		"BASE_DATOS_TLS":         "true",
		"LLAVE_DATOS_PERSONALES": "arn:aws:kms:sa-east-1:123456789012:key/abc",
	}
	for nombre, valor := range extra {
		todas[nombre] = valor
	}
	return func(nombre string) string { return todas[nombre] }
}

func TestLeerConfiguracion(t *testing.T) {
	t.Run("lee la base del proxy y la llave de los datos", func(t *testing.T) {
		config, err := leerConfiguracion(variables(nil))
		if err != nil || config.base.Usuario != "puriy_api" || config.llaveDatos != "arn:aws:kms:sa-east-1:123456789012:key/abc" {
			t.Errorf("leerConfiguracion() = %+v, %v", config, err)
		}
	})

	for _, falta := range []string{"LLAVE_DATOS_PERSONALES", "BASE_DATOS_HOST"} {
		t.Run("sin "+falta, func(t *testing.T) {
			_, err := leerConfiguracion(variables(map[string]string{falta: ""}))
			if err == nil || !strings.Contains(err.Error(), falta) {
				t.Errorf("leerConfiguracion() = %v, quiere un error que nombre %s", err, falta)
			}
		})
	}
}
