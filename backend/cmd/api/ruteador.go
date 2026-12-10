package main

import (
	"net/http"

	"github.com/andr2116d/puriy/backend/internal/acceso/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/acceso/httpapi"
	busquedahttp "github.com/andr2116d/puriy/backend/internal/busqueda/httpapi"
	programacionhttp "github.com/andr2116d/puriy/backend/internal/programacion/httpapi"
)

func nuevoRuteador(autorizacion *aplicacion.Autorizacion, programacion programacionhttp.Servicios, buscador busquedahttp.Buscador, eleccion busquedahttp.Eleccion) http.Handler {
	ruteador := http.NewServeMux()
	ruteador.HandleFunc("GET /api/salud", salud)
	httpapi.Registrar(ruteador, autorizacion)
	programacionhttp.Registrar(ruteador, autorizacion, programacion)
	busquedahttp.Registrar(ruteador, buscador, eleccion)
	return ruteador
}

func salud(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
}
