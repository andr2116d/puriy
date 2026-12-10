package main

import (
	"net/http"
	"time"

	"github.com/andr2116d/puriy/backend/internal/acceso/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/acceso/httpapi"
	busquedahttp "github.com/andr2116d/puriy/backend/internal/busqueda/httpapi"
	programacionhttp "github.com/andr2116d/puriy/backend/internal/programacion/httpapi"
	reservahttp "github.com/andr2116d/puriy/backend/internal/reserva/httpapi"
)

func nuevoRuteador(autorizacion *aplicacion.Autorizacion, programacion programacionhttp.Servicios, buscador busquedahttp.Buscador, eleccion busquedahttp.Eleccion, apartados reservahttp.Apartados) http.Handler {
	ruteador := http.NewServeMux()
	ruteador.HandleFunc("GET /api/salud", salud)
	httpapi.Registrar(ruteador, autorizacion)
	programacionhttp.Registrar(ruteador, autorizacion, programacion)
	busquedahttp.Registrar(ruteador, buscador, eleccion)
	reservahttp.Registrar(ruteador, autorizacion, apartados, time.Now)
	return ruteador
}

func salud(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
}
