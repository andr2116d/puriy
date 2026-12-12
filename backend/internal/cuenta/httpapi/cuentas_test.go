package httpapi_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/andr2116d/puriy/backend/internal/cuenta/dominio"
	"github.com/andr2116d/puriy/backend/internal/cuenta/httpapi"
)

type cuentasDePrueba struct {
	err      error
	conexion string
	registro dominio.Registro
	correo   string
	codigo   string
	llamadas int
}

func (c *cuentasDePrueba) Registrar(_ context.Context, conexion string, r dominio.Registro) error {
	c.llamadas++
	c.conexion, c.registro = conexion, r
	if c.err != nil {
		return c.err
	}
	return r.Normalizar().Revisar()
}

func (c *cuentasDePrueba) ReenviarCodigo(_ context.Context, conexion, correo string) error {
	c.llamadas++
	c.conexion, c.correo = conexion, correo
	return c.err
}

func (c *cuentasDePrueba) Confirmar(_ context.Context, correo, codigo string) error {
	c.llamadas++
	c.correo, c.codigo = correo, codigo
	return c.err
}

const registroCompleto = `{"nombres":"Ana María","apellidos":"Quispe Rojas","tipoDocumento":"DNI","numeroDocumento":"45678912",
"celular":"987654321","correo":"ana@correo.pe","contrasena":"viajes2026","terminos":"2026-12"}`

func pedir(t *testing.T, cuentas *cuentasDePrueba, proxies int, metodo, ruta, cuerpo string, cabeceras map[string]string) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()
	ruteador := http.NewServeMux()
	httpapi.Registrar(ruteador, cuentas, proxies)
	pedido := httptest.NewRequest(metodo, ruta, strings.NewReader(cuerpo))
	pedido.RemoteAddr = "10.0.0.5:51000"
	for nombre, valor := range cabeceras {
		pedido.Header.Set(nombre, valor)
	}
	respuesta := httptest.NewRecorder()
	ruteador.ServeHTTP(respuesta, pedido)
	var leido map[string]any
	if respuesta.Body.Len() > 0 {
		if err := json.Unmarshal(respuesta.Body.Bytes(), &leido); err != nil {
			t.Fatalf("la respuesta no es JSON: %q", respuesta.Body.String())
		}
	}
	return respuesta, leido
}

func TestCrearCuenta(t *testing.T) {
	t.Run("crea la cuenta y responde 201", func(t *testing.T) {
		cuentas := &cuentasDePrueba{}
		respuesta, _ := pedir(t, cuentas, 0, "POST", "/api/cuentas", registroCompleto, nil)

		if respuesta.Code != http.StatusCreated {
			t.Errorf("estado = %d, quiere 201", respuesta.Code)
		}
		quiere := dominio.Registro{Nombres: "Ana María", Apellidos: "Quispe Rojas", TipoDocumento: "DNI", NumeroDocumento: "45678912", Celular: "987654321", Correo: "ana@correo.pe", Contrasena: "viajes2026", Terminos: "2026-12"}
		if diff := cmp.Diff(quiere, cuentas.registro); diff != "" {
			t.Errorf("registro (-quiere +obtenido):\n%s", diff)
		}
	})

	t.Run("explica cada campo mal escrito con 400", func(t *testing.T) {
		malEscrito := strings.NewReplacer(`"45678912"`, `"4567891A"`, `"987654321"`, `"044123456"`).Replace(registroCompleto)
		respuesta, cuerpo := pedir(t, &cuentasDePrueba{}, 0, "POST", "/api/cuentas", malEscrito, nil)

		if respuesta.Code != http.StatusBadRequest || cuerpo["codigo"] != "datos-invalidos" {
			t.Fatalf("respuesta = %d %v, quiere 400 datos-invalidos", respuesta.Code, cuerpo)
		}
		quiere := map[string]any{"numeroDocumento": "El DNI debe tener 8 dígitos.", "celular": "El celular debe tener 9 dígitos y empezar con 9."}
		if diff := cmp.Diff(quiere, cuerpo["campos"]); diff != "" {
			t.Errorf("campos (-quiere +obtenido):\n%s", diff)
		}
	})

	t.Run("el mensaje del documento depende de su tipo", func(t *testing.T) {
		pasaporte := strings.NewReplacer(`"DNI"`, `"PAS"`, `"45678912"`, `"X1"`).Replace(registroCompleto)
		_, leido := pedir(t, &cuentasDePrueba{}, 0, "POST", "/api/cuentas", pasaporte, nil)

		if campos, _ := leido["campos"].(map[string]any); campos["numeroDocumento"] != "El pasaporte debe tener de 6 a 12 letras o números." {
			t.Errorf("campos = %v, quiere el mensaje del pasaporte", leido["campos"])
		}
	})

	rechazos := []struct {
		nombre  string
		err     error
		estado  int
		mensaje string
	}{
		{"documento con cuenta", dominio.ErrDocumentoRegistrado, http.StatusConflict, "Ya existe una cuenta con este documento."},
		{"correo con cuenta", dominio.ErrCorreoRegistrado, http.StatusConflict, "Ya existe una cuenta con este correo."},
		{"demasiados intentos", dominio.ErrDemasiadosIntentos, http.StatusTooManyRequests, "Hiciste demasiados intentos. Vuelve a intentarlo en una hora."},
		{"un servicio caído", errors.New("valkey caído"), http.StatusServiceUnavailable, "No pudimos crear tu cuenta. Intenta de nuevo en unos minutos."},
	}
	for _, r := range rechazos {
		t.Run(r.nombre, func(t *testing.T) {
			respuesta, cuerpo := pedir(t, &cuentasDePrueba{err: r.err}, 0, "POST", "/api/cuentas", registroCompleto, nil)

			if respuesta.Code != r.estado || cuerpo["error"] != r.mensaje {
				t.Errorf("respuesta = %d %v, quiere %d %q", respuesta.Code, cuerpo, r.estado, r.mensaje)
			}
			if strings.Contains(respuesta.Body.String(), "valkey") {
				t.Error("el detalle interno no debe salir al cliente")
			}
		})
	}

	t.Run("un cuerpo que no es JSON no llega al caso de uso", func(t *testing.T) {
		cuentas := &cuentasDePrueba{}
		respuesta, _ := pedir(t, cuentas, 0, "POST", "/api/cuentas", "{", nil)

		if respuesta.Code != http.StatusBadRequest || cuentas.llamadas != 0 {
			t.Errorf("estado = %d, llamadas = %d; quiere 400 sin llamar", respuesta.Code, cuentas.llamadas)
		}
	})

	t.Run("un cuerpo demasiado grande se rechaza", func(t *testing.T) {
		cuentas := &cuentasDePrueba{}
		grande := `{"nombres":"` + strings.Repeat("a", 10_000) + `"}`
		respuesta, _ := pedir(t, cuentas, 0, "POST", "/api/cuentas", grande, nil)

		if respuesta.Code != http.StatusBadRequest || cuentas.llamadas != 0 {
			t.Errorf("estado = %d, llamadas = %d; quiere 400 sin llamar", respuesta.Code, cuentas.llamadas)
		}
	})
}

func TestConexion(t *testing.T) {
	pruebas := []struct {
		nombre  string
		proxies int
		reenvio string
		quiere  string
	}{
		{nombre: "sin proxies es quien se conecta", quiere: "10.0.0.5"},
		{nombre: "sin proxies no se cree en X-Forwarded-For", reenvio: "1.1.1.1", quiere: "10.0.0.5"},
		{nombre: "detrás de CloudFront y el balanceador", proxies: 2, reenvio: "200.1.1.1, 130.176.0.9", quiere: "200.1.1.1"},
		{nombre: "lo que la persona inventa queda a la izquierda", proxies: 2, reenvio: "9.9.9.9, 200.1.1.1, 130.176.0.9", quiere: "200.1.1.1"},
		{nombre: "con menos saltos de los esperados es quien se conecta", proxies: 2, reenvio: "130.176.0.9", quiere: "10.0.0.5"},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			cuentas := &cuentasDePrueba{}
			cabeceras := map[string]string{}
			if p.reenvio != "" {
				cabeceras["X-Forwarded-For"] = p.reenvio
			}
			pedir(t, cuentas, p.proxies, "POST", "/api/cuentas", registroCompleto, cabeceras)

			if cuentas.conexion != p.quiere {
				t.Errorf("conexion = %q, quiere %q", cuentas.conexion, p.quiere)
			}
		})
	}
}

func TestConfirmarCorreo(t *testing.T) {
	t.Run("confirma con 204", func(t *testing.T) {
		cuentas := &cuentasDePrueba{}
		respuesta, _ := pedir(t, cuentas, 0, "POST", "/api/cuentas/confirmacion", `{"correo":"ana@correo.pe","codigo":"000007"}`, nil)

		if respuesta.Code != http.StatusNoContent || cuentas.correo != "ana@correo.pe" || cuentas.codigo != "000007" {
			t.Errorf("estado = %d, correo = %q, codigo = %q; quiere 204 con lo enviado", respuesta.Code, cuentas.correo, cuentas.codigo)
		}
	})

	rechazos := []struct {
		err     error
		estado  int
		codigo  string
		mensaje string
	}{
		{dominio.ErrCodigoInvalido, http.StatusUnprocessableEntity, "codigo-invalido", "El código no coincide. Revísalo en tu correo."},
		{dominio.ErrCodigoVencido, http.StatusUnprocessableEntity, "codigo-vencido", "El código venció. Pide uno nuevo."},
		{dominio.ErrDemasiadosIntentos, http.StatusTooManyRequests, "codigo-bloqueado", "Te equivocaste demasiadas veces. Pide un código nuevo."},
		{dominio.ErrDocumentoRegistrado, http.StatusConflict, "documento-registrado", "Ya existe una cuenta con este documento."},
	}
	for _, r := range rechazos {
		t.Run(r.codigo, func(t *testing.T) {
			respuesta, cuerpo := pedir(t, &cuentasDePrueba{err: r.err}, 0, "POST", "/api/cuentas/confirmacion", `{"correo":"ana@correo.pe","codigo":"000007"}`, nil)

			if respuesta.Code != r.estado || cuerpo["codigo"] != r.codigo || cuerpo["error"] != r.mensaje {
				t.Errorf("respuesta = %d %v, quiere %d %s %q", respuesta.Code, cuerpo, r.estado, r.codigo, r.mensaje)
			}
		})
	}
}

func TestReenviarCodigo(t *testing.T) {
	t.Run("responde 202 haya o no un registro pendiente", func(t *testing.T) {
		cuentas := &cuentasDePrueba{}
		respuesta, _ := pedir(t, cuentas, 0, "POST", "/api/cuentas/codigo", `{"correo":"ana@correo.pe"}`, nil)

		if respuesta.Code != http.StatusAccepted || cuentas.correo != "ana@correo.pe" || cuentas.conexion != "10.0.0.5" {
			t.Errorf("estado = %d, correo = %q, conexion = %q; quiere 202", respuesta.Code, cuentas.correo, cuentas.conexion)
		}
	})

	t.Run("cuenta para el límite por conexión", func(t *testing.T) {
		respuesta, _ := pedir(t, &cuentasDePrueba{err: dominio.ErrDemasiadosIntentos}, 0, "POST", "/api/cuentas/codigo", `{"correo":"ana@correo.pe"}`, nil)

		if respuesta.Code != http.StatusTooManyRequests {
			t.Errorf("estado = %d, quiere 429", respuesta.Code)
		}
	})
}
