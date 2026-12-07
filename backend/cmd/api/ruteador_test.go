package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRuteador(t *testing.T) {
	pruebas := []struct {
		nombre string
		metodo string
		ruta   string
		quiere int
	}{
		{nombre: "salud responde", metodo: http.MethodGet, ruta: "/api/salud", quiere: http.StatusOK},
		{nombre: "salud con método no permitido", metodo: http.MethodPost, ruta: "/api/salud", quiere: http.StatusMethodNotAllowed},
		{nombre: "ruta inexistente", metodo: http.MethodGet, ruta: "/api/no-existe", quiere: http.StatusNotFound},
		{nombre: "salud sin el prefijo api", metodo: http.MethodGet, ruta: "/salud", quiere: http.StatusNotFound},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			respuesta := httptest.NewRecorder()

			nuevoRuteador().ServeHTTP(respuesta, httptest.NewRequest(p.metodo, p.ruta, nil))

			if respuesta.Code != p.quiere {
				t.Errorf("%s %s = %d, quiere %d", p.metodo, p.ruta, respuesta.Code, p.quiere)
			}
		})
	}
}
