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
		"COLA_COMPROBANTES_URL":  "https://sqs.sa-east-1.amazonaws.com/1/puriy-project-dev-ventas-emitir-comprobante.fifo",
		"LLAVE_DATOS_PERSONALES": "alias/puriy-project-dev-datos-personales",
		"PROVEEDOR_SECRETO":      "arn:aws:secretsmanager:sa-east-1:1:secret:puriy-project-dev-comprobantes",
	}
}

func TestLeerConfiguracion(t *testing.T) {
	t.Run("con todas las variables", func(t *testing.T) {
		config, err := leerConfiguracion(func(nombre string) string { return completas()[nombre] })
		if err != nil {
			t.Fatalf("leerConfiguracion() = %v", err)
		}
		if config.bucket != "puriy-project-dev-documentos" || config.base.Usuario != "puriy_api" || config.proveedorCaido {
			t.Errorf("configuración = %+v", config)
		}
	})

	t.Run("el proveedor caído se pide a propósito", func(t *testing.T) {
		variables := completas()
		variables["PROVEEDOR_CAIDO"] = "true"
		config, err := leerConfiguracion(func(nombre string) string { return variables[nombre] })
		if err != nil || !config.proveedorCaido {
			t.Errorf("leerConfiguracion() = %+v, %v; quiere el proveedor caído", config, err)
		}
	})

	for _, falta := range []string{"BUCKET_DOCUMENTOS", "COLA_COMPROBANTES_URL", "LLAVE_DATOS_PERSONALES", "PROVEEDOR_SECRETO", "BASE_DATOS_HOST"} {
		t.Run("sin "+falta, func(t *testing.T) {
			variables := maps.Clone(completas())
			delete(variables, falta)
			if _, err := leerConfiguracion(func(nombre string) string { return variables[nombre] }); err == nil || !strings.Contains(err.Error(), falta) {
				t.Errorf("leerConfiguracion() = %v, quiere un error que nombre %s", err, falta)
			}
		})
	}

	t.Run("PROVEEDOR_CAIDO que no es booleano", func(t *testing.T) {
		variables := completas()
		variables["PROVEEDOR_CAIDO"] = "quizás"
		if _, err := leerConfiguracion(func(nombre string) string { return variables[nombre] }); err == nil || !strings.Contains(err.Error(), "PROVEEDOR_CAIDO") {
			t.Errorf("leerConfiguracion() = %v, quiere un error de PROVEEDOR_CAIDO", err)
		}
	})
}
