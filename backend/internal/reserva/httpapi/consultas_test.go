package httpapi_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
	"github.com/andr2116d/puriy/backend/internal/reserva/httpapi"
)

type consultasEnMemoria struct {
	err      error
	conexion string
	consulta dominio.Consulta
}

func (c *consultasEnMemoria) BuscarCompra(_ context.Context, conexion string, consulta dominio.Consulta) (dominio.CompraHecha, error) {
	c.conexion, c.consulta = conexion, consulta
	return dominio.CompraHecha{
		Codigo: "K7Q2MP", Origen: "Lima", Destino: "Trujillo", SaleEn: time.Date(2027, 1, 10, 20, 0, 0, 0, time.FixedZone("", -5*60*60)),
		Asientos: []int{12, 13}, TotalCentimos: 9000,
		Documentos: dominio.Documentos{BoletosListos: []int{12}},
	}, c.err
}

// consultas es lo que reciben las búsquedas de «Mis compras» en las pruebas.
var consultas httpapi.Consultas = &consultasEnMemoria{}

const busqueda = `{"codigo":"K7Q2MP","tipoDocumento":"DNI","numeroDocumento":"45678912"}`

func TestBuscarCompra(t *testing.T) {
	t.Run("sin cuenta encuentra la compra con el código y el documento", func(t *testing.T) {
		buscadas := &consultasEnMemoria{}
		consultas = buscadas
		t.Cleanup(func() { consultas = &consultasEnMemoria{} })

		respuesta := llamar(&apartadosEnMemoria{}, http.MethodPost, "/api/mis-compras", busqueda, nil)

		if respuesta.Code != http.StatusOK {
			t.Fatalf("POST mis-compras = %d %s, quiere 200", respuesta.Code, respuesta.Body)
		}
		quiere := map[string]any{
			"codigo": "K7Q2MP", "origen": "Lima", "destino": "Trujillo", "saleEn": "2027-01-10T20:00:00-05:00",
			"asientos": []any{float64(12), float64(13)}, "totalCentimos": float64(9000), "anulada": false,
			"documentos": map[string]any{"boletosListos": []any{float64(12)}, "comprobanteListo": false},
		}
		if diff := cmp.Diff(any(quiere), cuerpoDe(t, respuesta)); diff != "" {
			t.Errorf("cuerpo (-quiere +obtenido):\n%s", diff)
		}
		if diff := cmp.Diff(dominio.Consulta{Codigo: "K7Q2MP", TipoDocumento: "DNI", NumeroDocumento: "45678912"}, buscadas.consulta); diff != "" {
			t.Errorf("consulta (-quiere +obtenido):\n%s", diff)
		}
		if buscadas.conexion != "192.0.2.1" {
			t.Errorf("conexion = %q, quiere la de quien pide", buscadas.conexion)
		}
		if respuesta.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("Cache-Control = %q, quiere no-store", respuesta.Header().Get("Cache-Control"))
		}
	})
}

func TestBuscarCompraRechazada(t *testing.T) {
	var registro bytes.Buffer
	anterior := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&registro, nil)))
	t.Cleanup(func() {
		slog.SetDefault(anterior)
		consultas = &consultasEnMemoria{}
	})
	noEncontrada := map[string]any{"codigo": "compra-no-encontrada", "error": "No encontramos una compra con ese código y documento. Revisa los dos e inténtalo otra vez."}
	pruebas := []struct {
		nombre string
		err    error
		cuerpo string
		estado int
		quiere any
	}{
		{nombre: "con otro documento responde 404", err: dominio.ErrCompraNoEncontrada, cuerpo: busqueda, estado: 404, quiere: noEncontrada},
		{nombre: "un cuerpo que no es JSON", cuerpo: "codigo=K7Q2MP", estado: 400, quiere: map[string]any{"error": "El pedido no es válido."}},
		{nombre: "un cuerpo demasiado grande", cuerpo: `{"codigo":"` + strings.Repeat("A", 5000) + `"}`, estado: 400, quiere: map[string]any{"error": "El pedido no es válido."}},
		{nombre: "tras 10 fallos desde la misma conexión responde 429", err: dominio.ErrDemasiadosIntentos, cuerpo: busqueda, estado: 429, quiere: map[string]any{"codigo": "demasiados-intentos", "error": "Hiciste muchos intentos. Vuelve a buscar tu compra en 15 minutos."}},
		{nombre: "falla la base", err: errors.New("sin base"), cuerpo: busqueda, estado: 500, quiere: map[string]any{"error": "Internal Server Error"}},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			consultas = &consultasEnMemoria{err: p.err}

			respuesta := llamar(&apartadosEnMemoria{}, http.MethodPost, "/api/mis-compras", p.cuerpo, nil)

			if respuesta.Code != p.estado {
				t.Errorf("estado = %d, quiere %d", respuesta.Code, p.estado)
			}
			if diff := cmp.Diff(p.quiere, cuerpoDe(t, respuesta)); diff != "" {
				t.Errorf("cuerpo (-quiere +obtenido):\n%s", diff)
			}
		})
	}
	for _, secreto := range []string{"45678912", "K7Q2MP"} {
		if strings.Contains(registro.String(), secreto) {
			t.Errorf("los logs muestran %q: %s", secreto, registro.String())
		}
	}
}
