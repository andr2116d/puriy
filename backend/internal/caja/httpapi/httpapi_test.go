package httpapi_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	acceso "github.com/andr2116d/puriy/backend/internal/acceso/aplicacion"
	identidad "github.com/andr2116d/puriy/backend/internal/acceso/dominio"
	"github.com/andr2116d/puriy/backend/internal/caja/dominio"
	"github.com/andr2116d/puriy/backend/internal/caja/httpapi"
)

var ahora = time.Date(2027, 1, 10, 13, 0, 0, 0, time.UTC)

type cajaEnMemoria struct {
	caja    dominio.Caja
	err     error
	agente  string
	inicial int64
	contado map[dominio.Medio]int64
}

func (c *cajaEnMemoria) Lugares(context.Context) ([]dominio.Lugar, error) {
	return []dominio.Lugar{c.caja.Lugar}, c.err
}

func (c *cajaEnMemoria) Abierta(_ context.Context, agente string) (dominio.Caja, error) {
	c.agente = agente
	return c.caja, c.err
}

func (c *cajaEnMemoria) Abrir(_ context.Context, agente string, _, inicial int64) (dominio.Caja, error) {
	c.agente, c.inicial = agente, inicial
	return c.caja, c.err
}

func (c *cajaEnMemoria) Cerrar(_ context.Context, agente string, contado map[dominio.Medio]int64) (dominio.Cierre, error) {
	c.agente, c.contado = agente, contado
	if c.err != nil {
		return dominio.Cierre{}, c.err
	}
	return c.caja.Cerrar(contado, ahora)
}

type roles map[string]identidad.Rol

func (r roles) Verificar(_ context.Context, token string) (identidad.Identidad, error) {
	rol, ok := r[token]
	if !ok {
		return identidad.Identidad{}, identidad.ErrSinSesion
	}
	return identidad.Identidad{UsuarioID: token + "-1", Rol: rol}, nil
}

func llamar(caja *cajaEnMemoria, token, metodo, ruta, cuerpo string) *httptest.ResponseRecorder {
	ruteador := http.NewServeMux()
	verificador := roles{"agente": identidad.AgenteVentas, "pasajera": identidad.Pasajero, "embarque": identidad.AgenteEmbarque}
	httpapi.Registrar(ruteador, acceso.NuevaAutorizacion(verificador), caja, "https://puriy.pe", func() time.Time { return ahora })
	r := httptest.NewRequest(metodo, ruta, strings.NewReader(cuerpo))
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	respuesta := httptest.NewRecorder()
	ruteador.ServeHTTP(respuesta, r)
	return respuesta
}

func turno() dominio.Caja {
	return dominio.Caja{
		ID: "c-1", Lugar: dominio.Lugar{ID: 3, Nombre: "Terminal Trujillo", Ciudad: "Trujillo"}, InicialCentimos: 100_00, AbiertaEn: ahora,
		Ventas: []dominio.Venta{
			{Codigo: "K7Q2MP", Canal: dominio.Terminal, Medio: dominio.Efectivo, MontoCentimos: 300_00, HechaEn: ahora},
			{Codigo: "K7Q2MQ", Canal: dominio.Terminal, Medio: dominio.Tarjeta, MontoCentimos: 150_00, HechaEn: ahora},
		},
		Enlaces: []dominio.Enlace{
			{CompraID: "co-1", MontoCentimos: 45_00, VenceEn: ahora.Add(10 * time.Minute), Secreto: "s3creto"},
			{CompraID: "co-2", MontoCentimos: 45_00, VenceEn: ahora.Add(-time.Minute), Secreto: "viejo"},
		},
	}
}

func TestSoloElAgenteDeVentasUsaLaCaja(t *testing.T) {
	for _, p := range []struct {
		token  string
		codigo int
	}{{"", 401}, {"pasajera", 403}, {"embarque", 403}, {"agente", 200}} {
		if respuesta := llamar(&cajaEnMemoria{caja: turno()}, p.token, http.MethodGet, "/api/caja", ""); respuesta.Code != p.codigo {
			t.Errorf("GET /api/caja con %q = %d, quiere %d", p.token, respuesta.Code, p.codigo)
		}
	}
}

func TestVerLaCaja(t *testing.T) {
	caja := &cajaEnMemoria{caja: turno()}

	respuesta := llamar(caja, "agente", http.MethodGet, "/api/caja", "")

	var cuerpo struct {
		Terminal struct{ Ciudad string }
		Vendido  map[string]int64
		Ventas   []struct{ Codigo, Canal string }
		Enlaces  []struct {
			Estado, Direccion string
			SegundosRestantes int
		}
	}
	if err := json.Unmarshal(respuesta.Body.Bytes(), &cuerpo); err != nil {
		t.Fatalf("leer %s: %v", respuesta.Body, err)
	}
	if caja.agente != "agente-1" || cuerpo.Terminal.Ciudad != "Trujillo" || len(cuerpo.Ventas) != 2 || cuerpo.Ventas[0].Canal != "terminal" {
		t.Errorf("caja de %q = %+v", caja.agente, cuerpo)
	}
	if diff := cmp.Diff(map[string]int64{"efectivo": 300_00, "tarjeta": 150_00, "yape": 0, "en_linea": 0}, cuerpo.Vendido); diff != "" {
		t.Errorf("vendido (-quiere +obtenido):\n%s", diff)
	}
	if e := cuerpo.Enlaces[0]; e.Estado != "pendiente" || e.SegundosRestantes != 600 || e.Direccion != "https://puriy.pe/pagar/co-1#s3creto" {
		t.Errorf("enlace pendiente = %+v", e)
	}
	if e := cuerpo.Enlaces[1]; e.Estado != "vencido" || e.Direccion != "" {
		t.Errorf("enlace vencido = %+v, quiere sin dirección", e)
	}
}

func TestLaCajaMuestraLoQueDevolvio(t *testing.T) {
	conDevolucion := turno()
	conDevolucion.Devoluciones = []dominio.Devolucion{{Codigo: "ZZZZZZ", MontoCentimos: 45_00, HechaEn: ahora}}

	respuesta := llamar(&cajaEnMemoria{caja: conDevolucion}, "agente", http.MethodGet, "/api/caja", "")

	quiere := `"devoluciones":[{"codigo":"ZZZZZZ","montoCentimos":4500,"hechaEn":"` + ahora.Format(time.RFC3339) + `"}]`
	if respuesta.Code != 200 || !strings.Contains(respuesta.Body.String(), quiere) {
		t.Errorf("GET /api/caja = %d %s, quiere %s", respuesta.Code, respuesta.Body, quiere)
	}
}

func TestAbrirLaCaja(t *testing.T) {
	t.Run("responde 201 y acepta empezar en cero", func(t *testing.T) {
		caja := &cajaEnMemoria{caja: turno()}
		respuesta := llamar(caja, "agente", http.MethodPost, "/api/caja", `{"terminalId":3,"inicialCentimos":0}`)
		if respuesta.Code != 201 || caja.agente != "agente-1" || caja.inicial != 0 {
			t.Errorf("POST /api/caja = %d %s", respuesta.Code, respuesta.Body)
		}
	})

	for _, p := range []struct {
		nombre, cuerpo string
		err            error
		codigo         int
		quiere         string
	}{
		{"ya tiene una", `{"terminalId":3,"inicialCentimos":0}`, dominio.ErrCajaAbierta, 409, "caja-abierta"},
		{"terminal inventada", `{"terminalId":99,"inicialCentimos":0}`, dominio.ErrTerminalNoExiste, 400, "terminal-no-existe"},
		{"sin monto", `{"terminalId":3}`, nil, 400, "monto-invalido"},
		{"a nombre de otro", `{"terminalId":3,"inicialCentimos":0,"agente":"otro"}`, nil, 400, "monto-invalido"},
		{"falla la base", `{"terminalId":3,"inicialCentimos":0}`, errors.New("sin base"), 500, ""},
	} {
		t.Run(p.nombre, func(t *testing.T) {
			respuesta := llamar(&cajaEnMemoria{err: p.err}, "agente", http.MethodPost, "/api/caja", p.cuerpo)
			if respuesta.Code != p.codigo || !strings.Contains(respuesta.Body.String(), p.quiere) || strings.Contains(respuesta.Body.String(), "sin base") {
				t.Errorf("POST /api/caja = %d %s, quiere %d %s", respuesta.Code, respuesta.Body, p.codigo, p.quiere)
			}
		})
	}
}

func TestCerrarLaCaja(t *testing.T) {
	t.Run("muestra cada medio y la diferencia", func(t *testing.T) {
		respuesta := llamar(&cajaEnMemoria{caja: turno()}, "agente", http.MethodPost, "/api/caja/cierre",
			`{"efectivoCentimos":40000,"tarjetaCentimos":15000,"yapeCentimos":0}`)

		var cuerpo struct {
			DiferenciaCentimos int64
			Cuentas            []map[string]any
		}
		if err := json.Unmarshal(respuesta.Body.Bytes(), &cuerpo); err != nil || respuesta.Code != 200 {
			t.Fatalf("POST cierre = %d %s", respuesta.Code, respuesta.Body)
		}
		quiere := map[string]any{"medio": "efectivo", "vendidoCentimos": 30000.0, "devueltoCentimos": 0.0, "esperadoCentimos": 40000.0, "contadoCentimos": 40000.0, "diferenciaCentimos": 0.0}
		if diff := cmp.Diff(quiere, cuerpo.Cuentas[0]); diff != "" || cuerpo.DiferenciaCentimos != 0 {
			t.Errorf("cierre (-quiere +obtenido):\n%s diferencia %d", diff, cuerpo.DiferenciaCentimos)
		}
	})

	t.Run("pide los tres montos", func(t *testing.T) {
		caja := &cajaEnMemoria{caja: turno()}
		respuesta := llamar(caja, "agente", http.MethodPost, "/api/caja/cierre", `{"efectivoCentimos":40000}`)
		if respuesta.Code != 400 || caja.contado != nil {
			t.Errorf("POST cierre incompleto = %d %s, quiere 400 sin cerrar", respuesta.Code, respuesta.Body)
		}
	})

	t.Run("sin caja responde 404", func(t *testing.T) {
		respuesta := llamar(&cajaEnMemoria{err: dominio.ErrSinCaja}, "agente", http.MethodPost, "/api/caja/cierre",
			`{"efectivoCentimos":0,"tarjetaCentimos":0,"yapeCentimos":0}`)
		if respuesta.Code != 404 || !strings.Contains(respuesta.Body.String(), "sin-caja") {
			t.Errorf("POST cierre sin caja = %d %s", respuesta.Code, respuesta.Body)
		}
	})
}
