package main

import (
	"strings"
	"testing"
)

func TestConstruir(t *testing.T) {
	t.Setenv("AWS_REGION", "sa-east-1")

	pruebas := []struct {
		nombre    string
		variables map[string]string
		quiereErr string
	}{
		{nombre: "con el bucket", variables: map[string]string{"BUCKET_MEDIOS": "puriy-project-dev-medios"}},
		{nombre: "sin el bucket", variables: map[string]string{}, quiereErr: "BUCKET_MEDIOS"},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			manejador, err := construir(t.Context(), func(nombre string) string { return p.variables[nombre] })

			if p.quiereErr == "" && (err != nil || manejador == nil) {
				t.Errorf("construir() = %v, %v; quiere un manejador", manejador, err)
			}
			if p.quiereErr != "" && (err == nil || !strings.Contains(err.Error(), p.quiereErr)) {
				t.Errorf("construir() error = %v, quiere que nombre %s", err, p.quiereErr)
			}
		})
	}
}
