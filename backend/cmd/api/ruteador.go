package main

import (
	"net/http"

	"github.com/andr2116d/puriy/backend/internal/acceso/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/acceso/httpapi"
	programacionhttp "github.com/andr2116d/puriy/backend/internal/programacion/httpapi"
)

func nuevoRuteador(autorizacion *aplicacion.Autorizacion, programacion programacionhttp.Servicios) http.Handler {
	ruteador := http.NewServeMux()
	ruteador.HandleFunc("GET /api/salud", salud)
	httpapi.Registrar(ruteador, autorizacion)
	programacionhttp.Registrar(ruteador, autorizacion, programacion)
	return ruteador
}

func salud(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
}
