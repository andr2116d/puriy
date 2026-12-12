package main

import (
	"maps"
	"strings"
	"testing"
)

func completas() map[string]string {
	return map[string]string{
		"BASE_DATOS_HOST":        "puriy-project-dev.proxy-abc.sa-east-1.rds.amazonaws.com",
		"BASE_DATOS_NOMBRE":      "puriy",
		"BASE_DATOS_USUARIO":     "puriy_api",
		"BASE_DATOS_TLS":         "true",
		"BUCKET_DOCUMENTOS":      "puriy-project-dev-documentos",
		"LLAVE_DATOS_PERSONALES": "alias/puriy-project-dev-datos-personales",
		"LLAVE_FIRMA_BOLETOS":    "alias/puriy-project-dev-documentos-firma",
	}
}

func TestLeerConfiguracion(t *testing.T) {
	t.Run("con todas las variables", func(t *testing.T) {
		config, err := leerConfiguracion(func(nombre string) string { return completas()[nombre] })
		if err != nil {
			t.Fatalf("leerConfiguracion() = %v", err)
		}
		if config.bucket != "puriy-project-dev-documentos" || config.llaveDatos != "alias/puriy-project-dev-datos-personales" ||
			config.llaveFirma != "alias/puriy-project-dev-documentos-firma" || config.base.Usuario != "puriy_api" {
			t.Errorf("configuración = %+v", config)
		}
	})

	for _, falta := range []string{"BUCKET_DOCUMENTOS", "LLAVE_DATOS_PERSONALES", "LLAVE_FIRMA_BOLETOS", "BASE_DATOS_HOST"} {
		t.Run("sin "+falta, func(t *testing.T) {
			variables := maps.Clone(completas())
			delete(variables, falta)
			if _, err := leerConfiguracion(func(nombre string) string { return variables[nombre] }); err == nil || !strings.Contains(err.Error(), falta) {
				t.Errorf("leerConfiguracion() = %v, quiere un error que nombre %s", err, falta)
			}
		})
	}
}
