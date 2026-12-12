package main

import (
	"net/http"
	"time"

	"github.com/andr2116d/puriy/backend/internal/acceso/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/acceso/httpapi"
	busquedahttp "github.com/andr2116d/puriy/backend/internal/busqueda/httpapi"
	cuentahttp "github.com/andr2116d/puriy/backend/internal/cuenta/httpapi"
	programacionhttp "github.com/andr2116d/puriy/backend/internal/programacion/httpapi"
	reservahttp "github.com/andr2116d/puriy/backend/internal/reserva/httpapi"
)

// nuevoRuteador recibe cuántos saltos de confianza tiene X-Forwarded-For, con los que las rutas
// abiertas cuentan los intentos de cada conexión, y cómo revisar la conexión con la base.
func nuevoRuteador(autorizacion *aplicacion.Autorizacion, programacion programacionhttp.Servicios, busqueda busquedahttp.Servicios, reserva reservahttp.Servicios, cuentas cuentahttp.Cuentas, proxiesConfiables int, revisar revisarBase) http.Handler {
	ruteador := http.NewServeMux()
	ruteador.HandleFunc("GET /api/salud", salud)
	ruteador.HandleFunc("GET /api/salud/base", saludDeLaBase(revisar))
	httpapi.Registrar(ruteador, autorizacion)
	programacionhttp.Registrar(ruteador, autorizacion, programacion)
	busquedahttp.Registrar(ruteador, busqueda)
	reservahttp.Registrar(ruteador, autorizacion, reserva, proxiesConfiables, time.Now)
	cuentahttp.Registrar(ruteador, cuentas, proxiesConfiables)
	return ruteador
}

func salud(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
}
