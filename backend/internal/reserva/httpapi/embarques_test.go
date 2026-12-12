package httpapi_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	acceso "github.com/andr2116d/puriy/backend/internal/acceso/aplicacion"
	identidad "github.com/andr2116d/puriy/backend/internal/acceso/dominio"
	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
	"github.com/andr2116d/puriy/backend/internal/reserva/httpapi"
)

type escaneosEnMemoria struct {
	err      error
	llamadas int
	salida   int64
	codigo   string
	hechoPor string
}

func (e *escaneosEnMemoria) Escanear(_ context.Context, salidaID int64, codigo, hechoPor string) error {
	e.llamadas++
	e.salida, e.codigo, e.hechoPor = salidaID, codigo, hechoPor
	return e.err
}

// verificadorDeEmbarque reconoce al token por su nombre: «embarque», «ventas» o «pasajera».
type verificadorDeEmbarque struct{}

func (verificadorDeEmbarque) Verificar(_ context.Context, token string) (identidad.Identidad, error) {
	switch token {
	case "embarque":
		return identidad.Identidad{UsuarioID: "emb-1", Rol: identidad.AgenteEmbarque}, nil
	case "ventas":
		return identidad.Identidad{UsuarioID: "ven-1", Rol: identidad.AgenteVentas}, nil
	case "pasajera":
		return identidad.Identidad{UsuarioID: "pasajera-1", Rol: identidad.Pasajero}, nil
	}
	return identidad.Identidad{}, identidad.ErrSinSesion
}

func pedirEmbarque(escaneos *escaneosEnMemoria, salida, token, cuerpo string) *httptest.ResponseRecorder {
	ruteador := http.NewServeMux()
	httpapi.Registrar(ruteador, acceso.NuevaAutorizacion(verificadorDeEmbarque{}), httpapi.Servicios{Escaneos: escaneos}, 0, func() time.Time { return ahora })
	r := httptest.NewRequest(http.MethodPost, "/api/salidas/"+salida+"/embarques", strings.NewReader(cuerpo))
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	respuesta := httptest.NewRecorder()
	ruteador.ServeHTTP(respuesta, r)
	return respuesta
}

func TestEmbarque(t *testing.T) {
	const codigo = `{"codigo":"venta-1:2"}`
	pruebas := []struct {
		nombre   string
		salida   string
		token    string
		cuerpo   string
		err      error
		codigo   int
		quiere   map[string]any
		llamadas int
	}{
		{nombre: "embarca el boleto", salida: "7", token: "embarque", cuerpo: codigo,
			codigo: 201, quiere: map[string]any{"estado": "embarcado"}, llamadas: 1},
		{nombre: "sin sesión no entra", salida: "7", cuerpo: codigo, codigo: 401},
		{nombre: "un agente de ventas no embarca", salida: "7", token: "ventas", cuerpo: codigo, codigo: 403},
		{nombre: "un pasajero no embarca", salida: "7", token: "pasajera", cuerpo: codigo, codigo: 403},
		{nombre: "un cuerpo que no es JSON se rechaza", salida: "7", token: "embarque", cuerpo: `no es json`, codigo: 400,
			quiere: map[string]any{"error": "El pedido no es válido."}},
		{nombre: "una salida que no es un número se rechaza", salida: "abc", token: "embarque", cuerpo: codigo, codigo: 400,
			quiere: map[string]any{"error": "El pedido no es válido."}},
		{nombre: "quien embarca no viene en el cuerpo", salida: "7", token: "embarque", cuerpo: `{"codigo":"venta-1:2","hechoPor":"otro"}`, codigo: 400,
			quiere: map[string]any{"error": "El pedido no es válido."}},
		{nombre: "un código alterado responde 400", salida: "7", token: "embarque", cuerpo: codigo, err: dominio.ErrCodigoInvalido, codigo: 400,
			quiere: map[string]any{"error": "El código del boleto no es válido.", "codigo": "codigo-invalido"}, llamadas: 1},
		{nombre: "un boleto que no existe responde 404", salida: "7", token: "embarque", cuerpo: codigo, err: dominio.ErrBoletoNoExiste, codigo: 404,
			quiere: map[string]any{"error": "No encontramos ese boleto.", "codigo": "boleto-no-existe"}, llamadas: 1},
		{nombre: "un boleto de otra salida responde 409", salida: "7", token: "embarque", cuerpo: codigo, err: dominio.ErrOtraSalida, codigo: 409,
			quiere: map[string]any{"error": "Este boleto es de otra salida.", "codigo": "otra-salida"}, llamadas: 1},
		{nombre: "un boleto anulado responde 409", salida: "7", token: "embarque", cuerpo: codigo, err: dominio.ErrBoletoAnulado, codigo: 409,
			quiere: map[string]any{"error": "Este boleto fue anulado.", "codigo": "boleto-anulado"}, llamadas: 1},
		{nombre: "un boleto ya usado responde 409", salida: "7", token: "embarque", cuerpo: codigo, err: dominio.ErrBoletoYaUsado, codigo: 409,
			quiere: map[string]any{"error": "Este boleto ya se usó.", "codigo": "boleto-usado"}, llamadas: 1},
		{nombre: "una salida con el embarque cerrado responde 409", salida: "7", token: "embarque", cuerpo: codigo, err: dominio.ErrEmbarqueCerrado, codigo: 409,
			quiere: map[string]any{"error": "El embarque de esta salida ya se cerró.", "codigo": "embarque-cerrado"}, llamadas: 1},
		{nombre: "un error inesperado no cuenta detalles", salida: "7", token: "embarque", cuerpo: codigo, err: errors.New("se cayó la base"), codigo: 500,
			quiere: map[string]any{"error": "Internal Server Error"}, llamadas: 1},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			escaneos := &escaneosEnMemoria{err: p.err}

			respuesta := pedirEmbarque(escaneos, p.salida, p.token, p.cuerpo)

			if respuesta.Code != p.codigo {
				t.Fatalf("POST embarque = %d %s, quiere %d", respuesta.Code, respuesta.Body, p.codigo)
			}
			if escaneos.llamadas != p.llamadas {
				t.Errorf("llamadas al servicio = %d, quiere %d", escaneos.llamadas, p.llamadas)
			}
			if p.quiere != nil {
				if diff := cmp.Diff(p.quiere, cuerpoDe(t, respuesta)); diff != "" {
					t.Errorf("cuerpo (-quiere +obtiene):\n%s", diff)
				}
			}
		})
	}

	t.Run("la salida y el código vienen del pedido y quién embarca, del token", func(t *testing.T) {
		escaneos := &escaneosEnMemoria{}

		pedirEmbarque(escaneos, "7", "embarque", codigo)

		if escaneos.salida != 7 || escaneos.codigo != "venta-1:2" || escaneos.hechoPor != "emb-1" {
			t.Errorf("Escanear(%d, %q, %q), quiere 7, venta-1:2 y emb-1", escaneos.salida, escaneos.codigo, escaneos.hechoPor)
		}
	})
}
