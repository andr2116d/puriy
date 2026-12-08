package main

import (
	"net/http"

	"github.com/andr2116d/puriy/backend/internal/acceso/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/acceso/httpapi"
)

func nuevoRuteador(autorizacion *aplicacion.Autorizacion) http.Handler {
	ruteador := http.NewServeMux()
	ruteador.HandleFunc("GET /api/salud", salud)
	httpapi.Registrar(ruteador, autorizacion)
	return ruteador
}

func salud(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
}
