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
	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
	"github.com/andr2116d/puriy/backend/internal/reserva/httpapi"
)

type descargasEnMemoria struct {
	err      error
	llamadas int
	usuario  string
	codigo   string
	conexion string
	consulta dominio.Consulta
	descarga dominio.Descarga
}

func (d *descargasEnMemoria) DeCuenta(_ context.Context, usuarioID, codigo string, descarga dominio.Descarga) (string, error) {
	d.llamadas++
	d.usuario, d.codigo, d.descarga = usuarioID, codigo, descarga
	return "https://documentos.s3/boleto?firma", d.err
}

func (d *descargasEnMemoria) DeCompra(_ context.Context, conexion string, consulta dominio.Consulta, descarga dominio.Descarga) (string, error) {
	d.llamadas++
	d.conexion, d.consulta, d.descarga = conexion, consulta, descarga
	return "https://documentos.s3/boleto?firma", d.err
}

func pedirDescarga(descargas *descargasEnMemoria, metodo, ruta, token, cuerpo string) *httptest.ResponseRecorder {
	ruteador := http.NewServeMux()
	httpapi.Registrar(ruteador, acceso.NuevaAutorizacion(verificadorDeEmbarque{}), httpapi.Servicios{Descargas: descargas}, 0, func() time.Time { return ahora })
	r := httptest.NewRequest(metodo, ruta, strings.NewReader(cuerpo))
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	respuesta := httptest.NewRecorder()
	ruteador.ServeHTTP(respuesta, r)
	return respuesta
}

var enlaceFirmado = map[string]any{"enlace": "https://documentos.s3/boleto?firma"}

func TestDescargarDeLaCuenta(t *testing.T) {
	t.Run("entrega el enlace del boleto pedido sin guardarlo en ninguna caché", func(t *testing.T) {
		descargas := &descargasEnMemoria{}

		respuesta := pedirDescarga(descargas, http.MethodGet, "/api/mis-viajes/K7Q2MP/descarga?archivo=boleto&asiento=3", "pasajera", "")

		if respuesta.Code != http.StatusOK {
			t.Fatalf("GET descarga = %d %s, quiere 200", respuesta.Code, respuesta.Body)
		}
		if diff := cmp.Diff(any(enlaceFirmado), cuerpoDe(t, respuesta)); diff != "" {
			t.Errorf("cuerpo (-quiere +obtenido):\n%s", diff)
		}
		quiere := dominio.Descarga{Archivo: dominio.ArchivoBoleto, Asiento: 3}
		if descargas.usuario != "pasajera-1" || descargas.codigo != "K7Q2MP" || descargas.descarga != quiere {
			t.Errorf("DeCuenta(%q, %q, %+v), quiere la cuenta del token, K7Q2MP y %+v", descargas.usuario, descargas.codigo, descargas.descarga, quiere)
		}
		if respuesta.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("Cache-Control = %q, quiere no-store", respuesta.Header().Get("Cache-Control"))
		}
	})

	t.Run("el comprobante no lleva asiento", func(t *testing.T) {
		descargas := &descargasEnMemoria{}

		pedirDescarga(descargas, http.MethodGet, "/api/mis-viajes/K7Q2MP/descarga?archivo=comprobante", "pasajera", "")

		if quiere := (dominio.Descarga{Archivo: dominio.ArchivoComprobante}); descargas.descarga != quiere {
			t.Errorf("descarga = %+v, quiere %+v", descargas.descarga, quiere)
		}
	})

	pruebas := []struct {
		nombre   string
		ruta     string
		token    string
		err      error
		codigo   int
		quiere   any
		llamadas int
	}{
		{nombre: "sin sesión no entra", ruta: "?archivo=boleto&asiento=3", codigo: 401},
		{nombre: "un asiento que no es un número", ruta: "?archivo=boleto&asiento=tres", token: "pasajera", codigo: 400,
			quiere: map[string]any{"error": "El pedido no es válido."}},
		{nombre: "un boleto ajeno responde que no existe", ruta: "?archivo=boleto&asiento=3", token: "pasajera", err: dominio.ErrArchivoNoExiste, codigo: 404, llamadas: 1,
			quiere: map[string]any{"codigo": "archivo-no-existe", "error": "No encontramos ese archivo."}},
		{nombre: "un boleto que todavía se genera", ruta: "?archivo=boleto&asiento=3", token: "pasajera", err: dominio.ErrArchivoEnPreparacion, codigo: 409, llamadas: 1,
			quiere: map[string]any{"codigo": "archivo-en-preparacion", "error": "Todavía se está preparando. Inténtalo de nuevo en unos minutos."}},
		{nombre: "un error inesperado no cuenta detalles", ruta: "?archivo=boleto&asiento=3", token: "pasajera", err: errors.New("sin credenciales"), codigo: 500, llamadas: 1,
			quiere: map[string]any{"error": "Internal Server Error"}},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			descargas := &descargasEnMemoria{err: p.err}

			respuesta := pedirDescarga(descargas, http.MethodGet, "/api/mis-viajes/K7Q2MP/descarga"+p.ruta, p.token, "")

			if respuesta.Code != p.codigo || descargas.llamadas != p.llamadas {
				t.Fatalf("GET descarga = %d %s con %d llamadas, quiere %d con %d", respuesta.Code, respuesta.Body, descargas.llamadas, p.codigo, p.llamadas)
			}
			if p.quiere != nil {
				if diff := cmp.Diff(p.quiere, cuerpoDe(t, respuesta)); diff != "" {
					t.Errorf("cuerpo (-quiere +obtenido):\n%s", diff)
				}
			}
		})
	}
}

func TestDescargarSinCuenta(t *testing.T) {
	const pedido = `{"codigo":"K7Q2MP","tipoDocumento":"DNI","numeroDocumento":"45678912","archivo":"boleto","asiento":3}`

	t.Run("con el código y el documento entrega el enlace", func(t *testing.T) {
		descargas := &descargasEnMemoria{}

		respuesta := pedirDescarga(descargas, http.MethodPost, "/api/mis-compras/descarga", "", pedido)

		if respuesta.Code != http.StatusOK {
			t.Fatalf("POST descarga = %d %s, quiere 200", respuesta.Code, respuesta.Body)
		}
		if diff := cmp.Diff(any(enlaceFirmado), cuerpoDe(t, respuesta)); diff != "" {
			t.Errorf("cuerpo (-quiere +obtenido):\n%s", diff)
		}
		quiere := dominio.Consulta{Codigo: "K7Q2MP", TipoDocumento: "DNI", NumeroDocumento: "45678912"}
		if descargas.consulta != quiere || descargas.descarga != (dominio.Descarga{Archivo: dominio.ArchivoBoleto, Asiento: 3}) || descargas.conexion != "192.0.2.1" {
			t.Errorf("DeCompra(%q, %+v, %+v), quiere la conexión, la consulta y el boleto 3", descargas.conexion, descargas.consulta, descargas.descarga)
		}
	})

	pruebas := []struct {
		nombre string
		cuerpo string
		err    error
		codigo int
		quiere any
	}{
		{nombre: "con otro documento responde 404", cuerpo: pedido, err: dominio.ErrCompraNoEncontrada, codigo: 404,
			quiere: map[string]any{"codigo": "compra-no-encontrada", "error": "No encontramos una compra con ese código y documento. Revisa los dos e inténtalo otra vez."}},
		{nombre: "tras 10 fallos responde 429", cuerpo: pedido, err: dominio.ErrDemasiadosIntentos, codigo: 429,
			quiere: map[string]any{"codigo": "demasiados-intentos", "error": "Hiciste muchos intentos. Vuelve a buscar tu compra en 15 minutos."}},
		{nombre: "un cuerpo que no es JSON", cuerpo: "codigo=K7Q2MP", codigo: 400, quiere: map[string]any{"error": "El pedido no es válido."}},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			respuesta := pedirDescarga(&descargasEnMemoria{err: p.err}, http.MethodPost, "/api/mis-compras/descarga", "", p.cuerpo)

			if respuesta.Code != p.codigo {
				t.Errorf("estado = %d, quiere %d", respuesta.Code, p.codigo)
			}
			if diff := cmp.Diff(p.quiere, cuerpoDe(t, respuesta)); diff != "" {
				t.Errorf("cuerpo (-quiere +obtenido):\n%s", diff)
			}
		})
	}
}
