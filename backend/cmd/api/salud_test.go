package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/andr2116d/puriy/backend/internal/basedatos"
)

func TestSaludDeLaBase(t *testing.T) {
	pedir := func(revisar revisarBase) (*httptest.ResponseRecorder, map[string]any) {
		t.Helper()
		respuesta := httptest.NewRecorder()
		saludDeLaBase(revisar).ServeHTTP(respuesta, httptest.NewRequest(http.MethodGet, "/api/salud/base", nil))
		var cuerpo map[string]any
		if err := json.Unmarshal(respuesta.Body.Bytes(), &cuerpo); err != nil {
			t.Fatalf("leer la respuesta: %v", err)
		}
		return respuesta, cuerpo
	}

	t.Run("con la base arriba dice que está conectada, si va cifrada y cuánto tardó", func(t *testing.T) {
		respuesta, cuerpo := pedir(func(context.Context) (basedatos.Revision, error) {
			return basedatos.Revision{TLS: true, Latencia: 3 * time.Millisecond}, nil
		})

		if respuesta.Code != http.StatusOK || respuesta.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("estado %d, Cache-Control %q; quiere 200 y no-store", respuesta.Code, respuesta.Header().Get("Cache-Control"))
		}
		if diff := cmp.Diff(map[string]any{"base": "conectada", "tls": true, "latenciaMs": float64(3)}, cuerpo); diff != "" {
			t.Errorf("cuerpo (-quiere +obtenido):\n%s", diff)
		}
	})

	t.Run("con la base caída responde 503 sin contar el detalle", func(t *testing.T) {
		respuesta, cuerpo := pedir(func(context.Context) (basedatos.Revision, error) {
			return basedatos.Revision{}, errors.New("dial tcp 10.10.3.4:5432: connection refused")
		})

		if respuesta.Code != http.StatusServiceUnavailable {
			t.Errorf("estado = %d, quiere 503", respuesta.Code)
		}
		if diff := cmp.Diff(map[string]any{"base": "sin conexión"}, cuerpo); diff != "" {
			t.Errorf("cuerpo (-quiere +obtenido):\n%s", diff)
		}
	})

	t.Run("no espera más de 2 segundos a la base", func(t *testing.T) {
		var plazo time.Time
		pedir(func(ctx context.Context) (basedatos.Revision, error) {
			plazo, _ = ctx.Deadline()
			return basedatos.Revision{}, nil
		})

		if restante := time.Until(plazo); restante <= 0 || restante > 2*time.Second {
			t.Errorf("plazo restante = %v, quiere hasta 2 s", restante)
		}
	})
}
