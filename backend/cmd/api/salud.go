package main

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/andr2116d/puriy/backend/internal/basedatos"
)

// plazoDeRevision corta la espera si la base no responde: quien consulta el estado no debe colgarse.
const plazoDeRevision = 2 * time.Second

type revisarBase func(ctx context.Context) (basedatos.Revision, error)

// saludDeLaBase muestra si la API está conectada a PostgreSQL. El balanceador no la usa: si la base
// tiene un tropiezo, sacaría de servicio a todas las tareas a la vez, y para eso está /api/salud.
func saludDeLaBase(revisar revisarBase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancelar := context.WithTimeout(r.Context(), plazoDeRevision)
		defer cancelar()
		revision, err := revisar(ctx)
		if err != nil {
			slog.ErrorContext(r.Context(), "la base no responde", "error", err)
			responderSalud(w, r, http.StatusServiceUnavailable, map[string]any{"base": "sin conexión"})
			return
		}
		responderSalud(w, r, http.StatusOK, map[string]any{"base": "conectada", "tls": revision.TLS, "latenciaMs": revision.Latencia.Milliseconds()})
	}
}

func responderSalud(w http.ResponseWriter, r *http.Request, estado int, cuerpo map[string]any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(estado)
	if err := json.NewEncoder(w).Encode(cuerpo); err != nil {
		slog.ErrorContext(r.Context(), "falló la respuesta", "ruta", r.Pattern, "error", err)
	}
}
