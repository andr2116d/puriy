package main

import (
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/andr2116d/puriy/backend/internal/acceso/cognito"
	"github.com/andr2116d/puriy/backend/internal/basedatos"
)

func variables(valores map[string]string) func(string) string {
	return func(nombre string) string { return valores[nombre] }
}

func completas() map[string]string {
	return map[string]string{
		"COGNITO_EMISOR_PASAJEROS":  "https://cognito-idp.sa-east-1.amazonaws.com/sa-east-1_Pasajeros",
		"COGNITO_CLIENTE_PASAJEROS": "cliente-pasajeros",
		"COGNITO_EMISOR_PERSONAL":   "https://cognito-idp.sa-east-1.amazonaws.com/sa-east-1_Personal",
		"COGNITO_CLIENTE_PERSONAL":  "cliente-personal",
		"BASE_DATOS_HOST":           "puriy-project-dev.abc.sa-east-1.rds.amazonaws.com",
		"BASE_DATOS_NOMBRE":         "puriy",
		"BASE_DATOS_USUARIO":        "puriy_api",
		"BASE_DATOS_TLS":            "true",
		"BUCKET_MEDIOS":             "puriy-project-dev-medios",
	}
}

func TestLeerConfiguracion(t *testing.T) {
	obtenida, err := leerConfiguracion(variables(completas()))
	if err != nil {
		t.Fatalf("leerConfiguracion() error = %v", err)
	}

	quiere := configuracion{
		puerto: "8080",
		emisores: []cognito.Emisor{
			{
				URL:       "https://cognito-idp.sa-east-1.amazonaws.com/sa-east-1_Pasajeros",
				URLLlaves: "https://cognito-idp.sa-east-1.amazonaws.com/sa-east-1_Pasajeros/.well-known/jwks.json",
				ClienteID: "cliente-pasajeros",
			},
			{
				URL:       "https://cognito-idp.sa-east-1.amazonaws.com/sa-east-1_Personal",
				URLLlaves: "https://cognito-idp.sa-east-1.amazonaws.com/sa-east-1_Personal/.well-known/jwks.json",
				ClienteID: "cliente-personal",
				Personal:  true,
			},
		},
		base: basedatos.Configuracion{
			Host:    "puriy-project-dev.abc.sa-east-1.rds.amazonaws.com",
			Puerto:  5432,
			Nombre:  "puriy",
			Usuario: "puriy_api",
			TLS:     true,
		},
		bucketMedios: "puriy-project-dev-medios",
	}
	if diff := cmp.Diff(quiere, obtenida, cmp.AllowUnexported(configuracion{})); diff != "" {
		t.Errorf("leerConfiguracion() (-quiere +obtenida):\n%s", diff)
	}
}

func TestLeerConfiguracionConPuerto(t *testing.T) {
	valores := completas()
	valores["PUERTO"] = "9090"

	obtenida, err := leerConfiguracion(variables(valores))

	if err != nil || obtenida.puerto != "9090" {
		t.Errorf("leerConfiguracion() puerto = %q, %v, quiere 9090, nil", obtenida.puerto, err)
	}
}

func TestLeerConfiguracionIncompleta(t *testing.T) {
	for nombre := range completas() {
		t.Run("sin "+nombre, func(t *testing.T) {
			valores := completas()
			delete(valores, nombre)

			_, err := leerConfiguracion(variables(valores))

			if err == nil || !strings.Contains(err.Error(), nombre) {
				t.Errorf("leerConfiguracion() error = %v, quiere uno que nombre %s", err, nombre)
			}
		})
	}
}
