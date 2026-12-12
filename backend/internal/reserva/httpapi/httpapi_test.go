package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	acceso "github.com/andr2116d/puriy/backend/internal/acceso/aplicacion"
	identidad "github.com/andr2116d/puriy/backend/internal/acceso/dominio"
	programacion "github.com/andr2116d/puriy/backend/internal/programacion/dominio"
	"github.com/andr2116d/puriy/backend/internal/reserva/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
	"github.com/andr2116d/puriy/backend/internal/reserva/httpapi"
)

var ahora = time.Date(2027, 1, 10, 15, 0, 0, 0, time.UTC)

const sesion = "7b0f9c1e-2d4a-4c55-9a53-1f0e8f7b6a11"

type apartadosEnMemoria struct {
	err    error
	pedido aplicacion.Pedido
	suelta string
}

func (a *apartadosEnMemoria) Mapa(context.Context, int64, programacion.Tramo, string) (dominio.Mapa, error) {
	return dominio.Mapa{Asientos: []dominio.AsientoDelMapa{{Numero: 1, Piso: 1, Fila: 1, Columna: 1, TipoAsiento: "Cama 160°", Preferencial: true, PrecioCentimos: 4500, Estado: dominio.Libre}}}, a.err
}

func (a *apartadosEnMemoria) Apartar(_ context.Context, pedido aplicacion.Pedido) (dominio.Compra, error) {
	a.pedido = pedido
	return compra(), a.err
}

func (a *apartadosEnMemoria) Soltar(_ context.Context, _, titular string, _ int) error {
	a.suelta = titular
	return a.err
}

func (a *apartadosEnMemoria) Compra(context.Context, string, string) (dominio.Compra, error) {
	return compra(), a.err
}

func compra() dominio.Compra {
	return dominio.Compra{ID: "c-1", SalidaID: 7, Tramo: programacion.Tramo{Origen: 1, Destino: 2}, VenceEn: ahora.Add(9 * time.Minute), Asientos: []dominio.Apartado{{Asiento: 12}}}
}

type verificador struct{}

func (verificador) Verificar(context.Context, string) (identidad.Identidad, error) {
	return identidad.Identidad{UsuarioID: "pasajera-1", Rol: identidad.Pasajero}, nil
}

func llamar(apartados *apartadosEnMemoria, metodo, ruta, cuerpo string, cabeceras map[string]string) *httptest.ResponseRecorder {
	ruteador := http.NewServeMux()
	httpapi.Registrar(ruteador, acceso.NuevaAutorizacion(verificador{}), httpapi.Servicios{Apartados: apartados, Datos: datos, Pagos: pagos, Consultas: consultas}, 0, func() time.Time { return ahora })
	r := httptest.NewRequest(metodo, ruta, strings.NewReader(cuerpo))
	for nombre, valor := range cabeceras {
		r.Header.Set(nombre, valor)
	}
	respuesta := httptest.NewRecorder()
	ruteador.ServeHTTP(respuesta, r)
	return respuesta
}

func cuerpoDe(t *testing.T, respuesta *httptest.ResponseRecorder) any {
	t.Helper()
	var cuerpo any
	if err := json.Unmarshal(respuesta.Body.Bytes(), &cuerpo); err != nil {
		t.Fatalf("leer %q: %v", respuesta.Body.String(), err)
	}
	return cuerpo
}

type datosEnMemoria struct {
	err      error
	viajeros dominio.Viajeros
}

func (d *datosEnMemoria) Guardar(_ context.Context, _, _ string, viajeros dominio.Viajeros) error {
	d.viajeros = viajeros
	return d.err
}

// datos es lo que reciben los pedidos de pasajeros en las pruebas.
var datos httpapi.Datos = &datosEnMemoria{}

const pedidoValido = `{"origen":1,"destino":2,"asiento":12}`

var invitada = map[string]string{"X-Sesion-Compra": sesion}

func TestApartar(t *testing.T) {
	t.Run("responde 201 con la compra y el tiempo que le queda", func(t *testing.T) {
		apartados := &apartadosEnMemoria{}

		respuesta := llamar(apartados, http.MethodPost, "/api/salidas/7/apartados", pedidoValido, invitada)

		quiere := map[string]any{"id": "c-1", "salidaId": float64(7), "origen": float64(1), "destino": float64(2), "segundosRestantes": float64(540), "asientos": []any{map[string]any{"numero": float64(12), "necesitaPreferencial": false}}}
		if respuesta.Code != http.StatusCreated {
			t.Fatalf("POST apartados = %d %s, quiere 201", respuesta.Code, respuesta.Body)
		}
		if diff := cmp.Diff(quiere, cuerpoDe(t, respuesta)); diff != "" {
			t.Errorf("cuerpo (-quiere +obtenido):\n%s", diff)
		}
		quierePedido := aplicacion.Pedido{SalidaID: 7, Tramo: programacion.Tramo{Origen: 1, Destino: 2}, Titular: "navegador:" + sesion, Asiento: 12}
		if diff := cmp.Diff(quierePedido, apartados.pedido); diff != "" {
			t.Errorf("pedido (-quiere +obtenido):\n%s", diff)
		}
	})

	t.Run("con sesión la compra es de la cuenta", func(t *testing.T) {
		apartados := &apartadosEnMemoria{}

		llamar(apartados, http.MethodPost, "/api/salidas/7/apartados", pedidoValido, map[string]string{"Authorization": "Bearer t", "X-Sesion-Compra": sesion})

		if apartados.pedido.Titular != "cuenta:pasajera-1" {
			t.Errorf("titular = %q, quiere cuenta:pasajera-1", apartados.pedido.Titular)
		}
	})

	t.Run("pedidos mal formados", func(t *testing.T) {
		pruebas := []struct {
			nombre    string
			ruta      string
			cuerpo    string
			cabeceras map[string]string
		}{
			{nombre: "sin identificarse", ruta: "/api/salidas/7/apartados", cuerpo: pedidoValido},
			{nombre: "una sesión demasiado corta", ruta: "/api/salidas/7/apartados", cuerpo: pedidoValido, cabeceras: map[string]string{"X-Sesion-Compra": "abc"}},
			{nombre: "una salida que no es un número", ruta: "/api/salidas/x/apartados", cuerpo: pedidoValido, cabeceras: invitada},
			{nombre: "un cuerpo que no es JSON", ruta: "/api/salidas/7/apartados", cuerpo: "{", cabeceras: invitada},
		}
		for _, p := range pruebas {
			t.Run(p.nombre, func(t *testing.T) {
				if respuesta := llamar(&apartadosEnMemoria{}, http.MethodPost, p.ruta, p.cuerpo, p.cabeceras); respuesta.Code != http.StatusBadRequest {
					t.Errorf("POST %s = %d, quiere 400", p.ruta, respuesta.Code)
				}
			})
		}
	})

	t.Run("cada regla responde su estado, su código y su mensaje", func(t *testing.T) {
		pruebas := []struct {
			regla   error
			estado  int
			codigo  string
			mensaje string
		}{
			{dominio.ErrAsientoOcupado, 409, "asiento-ocupado", "Ese asiento acaba de ocuparse. Elige otro."},
			{dominio.ErrDemasiadosAsientos, 400, "demasiados-asientos", "Puedes elegir hasta 5 asientos por compra."},
			{dominio.ErrDemasiadasCompras, 429, "demasiadas-compras", "Ya tienes 2 compras con asientos apartados. Termina o suelta una para seguir."},
			{dominio.ErrCompraVencida, 409, "compra-vencida", "Tus asientos se liberaron. Elígelos de nuevo."},
			{dominio.ErrCompraNoExiste, 404, "compra-vencida", "Tus asientos se liberaron. Elígelos de nuevo."},
			{dominio.ErrCompraDeOtroViaje, 409, "otro-viaje", "Esa compra es de otro viaje."},
			{dominio.ErrSoloPreferencial, 400, "solo-preferencial", "Es un asiento preferencial: indica que el pasajero lo necesita."},
			{dominio.ErrViajeNoDisponible, 404, "viaje-no-disponible", "Este viaje ya no está a la venta."},
			{dominio.ErrAsientoNoExiste, 404, "asiento-no-existe", "Ese asiento no está a la venta en este viaje."},
			{errors.New("se cayó la base"), 500, "", "Internal Server Error"},
		}
		for _, p := range pruebas {
			t.Run(p.regla.Error(), func(t *testing.T) {
				respuesta := llamar(&apartadosEnMemoria{err: p.regla}, http.MethodPost, "/api/salidas/7/apartados", pedidoValido, invitada)

				quiere := map[string]any{"error": p.mensaje}
				if p.codigo != "" {
					quiere["codigo"] = p.codigo
				}
				if respuesta.Code != p.estado {
					t.Errorf("estado = %d, quiere %d", respuesta.Code, p.estado)
				}
				if diff := cmp.Diff(any(quiere), cuerpoDe(t, respuesta)); diff != "" {
					t.Errorf("cuerpo (-quiere +obtenido):\n%s", diff)
				}
			})
		}
	})
}

func TestMapaCompraYSoltar(t *testing.T) {
	t.Run("el mapa no se guarda en ninguna caché", func(t *testing.T) {
		respuesta := llamar(&apartadosEnMemoria{}, http.MethodGet, "/api/salidas/7/asientos?origen=1&destino=2", "", nil)

		quiere := map[string]any{"asientos": []any{map[string]any{"numero": float64(1), "piso": float64(1), "fila": float64(1), "columna": float64(1), "tipoAsiento": "Cama 160°", "preferencial": true, "precioCentimos": float64(4500), "estado": "libre"}}}
		if respuesta.Code != http.StatusOK || respuesta.Header().Get("Cache-Control") != "no-store" {
			t.Fatalf("GET asientos = %d con caché %q, quiere 200 con no-store", respuesta.Code, respuesta.Header().Get("Cache-Control"))
		}
		if diff := cmp.Diff(any(quiere), cuerpoDe(t, respuesta)); diff != "" {
			t.Errorf("cuerpo (-quiere +obtenido):\n%s", diff)
		}
	})

	t.Run("el mapa sin tramo responde 400", func(t *testing.T) {
		if respuesta := llamar(&apartadosEnMemoria{}, http.MethodGet, "/api/salidas/7/asientos?origen=2&destino=1", "", nil); respuesta.Code != http.StatusBadRequest {
			t.Errorf("GET asientos = %d, quiere 400", respuesta.Code)
		}
	})

	t.Run("la compra se consulta y se sueltan sus asientos", func(t *testing.T) {
		if respuesta := llamar(&apartadosEnMemoria{}, http.MethodGet, "/api/compras/c-1", "", invitada); respuesta.Code != http.StatusOK {
			t.Errorf("GET compra = %d, quiere 200", respuesta.Code)
		}
		apartados := &apartadosEnMemoria{}
		respuesta := llamar(apartados, http.MethodDelete, "/api/compras/c-1/asientos/12", "", invitada)
		if respuesta.Code != http.StatusNoContent || apartados.suelta != "navegador:"+sesion {
			t.Errorf("DELETE asiento = %d de %q, quiere 204 del navegador", respuesta.Code, apartados.suelta)
		}
	})
}

const viajeros = `{"pasajeros":[{"asiento":3,"tipoDocumento":"DNI","numeroDocumento":"45678912","nombres":"Ana","apellidos":"Quispe","fechaNacimiento":"1990-03-02"}],"contacto":{"correo":"ana@correo.test","celular":"987654321","tipoDocumento":"DNI","numeroDocumento":"70000001"},"ruc":""}`

func TestPasajeros(t *testing.T) {
	guardados := &datosEnMemoria{}
	datos = guardados
	t.Cleanup(func() { datos = &datosEnMemoria{} })

	respuesta := llamar(&apartadosEnMemoria{}, http.MethodPut, "/api/compras/c-1/pasajeros", viajeros, invitada)

	if respuesta.Code != http.StatusNoContent {
		t.Fatalf("PUT pasajeros = %d %s, quiere 204", respuesta.Code, respuesta.Body)
	}
	quiere := dominio.Viajeros{
		Pasajeros: []dominio.Pasajero{{Asiento: 3, TipoDocumento: "DNI", NumeroDocumento: "45678912", Nombres: "Ana", Apellidos: "Quispe", Nacimiento: time.Date(1990, 3, 2, 0, 0, 0, 0, time.UTC)}},
		Contacto:  dominio.Contacto{Correo: "ana@correo.test", Celular: "987654321", TipoDocumento: "DNI", NumeroDocumento: "70000001"},
	}
	if diff := cmp.Diff(quiere, guardados.viajeros); diff != "" {
		t.Errorf("viajeros (-quiere +obtenido):\n%s", diff)
	}
}

func TestPasajerosRechazados(t *testing.T) {
	var registro bytes.Buffer
	anterior := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&registro, nil)))
	t.Cleanup(func() {
		slog.SetDefault(anterior)
		datos = &datosEnMemoria{}
	})
	pruebas := []struct {
		nombre string
		err    error
		cuerpo string
		estado int
		quiere map[string]any
	}{
		{nombre: "documento repetido", err: dominio.ErrDocumentoRepetido, cuerpo: viajeros, estado: 409,
			quiere: map[string]any{"codigo": "documento-repetido", "error": "Esta persona ya tiene un asiento en este viaje."}},
		{nombre: "RUC corto", err: dominio.DatoInvalido{Campo: "ruc", Regla: dominio.ErrRUCInvalido}, cuerpo: viajeros, estado: 400,
			quiere: map[string]any{"codigo": "datos-invalidos", "campo": "ruc", "error": "El RUC tiene 11 dígitos."}},
		{nombre: "fecha mal escrita", cuerpo: strings.Replace(viajeros, "1990-03-02", "02/03/1990", 1), estado: 400,
			quiere: map[string]any{"codigo": "datos-invalidos", "campo": "pasajeros.0.fechaNacimiento", "error": "Revisa la fecha de nacimiento."}},
		{nombre: "el correo ya tiene 2 compras en curso", err: dominio.ErrDemasiadasCompras, cuerpo: viajeros, estado: 429,
			quiere: map[string]any{"codigo": "demasiadas-compras", "error": "Ya tienes 2 compras con asientos apartados. Termina o suelta una para seguir."}},
		{nombre: "documento de quien compra mal escrito", err: dominio.DatoInvalido{Campo: "contacto.numeroDocumento", Regla: dominio.ErrDocumentoInvalido}, cuerpo: viajeros, estado: 400,
			quiere: map[string]any{"codigo": "datos-invalidos", "campo": "contacto.numeroDocumento", "error": "Revisa el número de documento."}},
		{nombre: "falla el cifrado", err: errors.New("KMS no responde"), cuerpo: viajeros, estado: 500,
			quiere: map[string]any{"error": "Internal Server Error"}},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			datos = &datosEnMemoria{err: p.err}

			respuesta := llamar(&apartadosEnMemoria{}, http.MethodPut, "/api/compras/c-1/pasajeros", p.cuerpo, invitada)

			if respuesta.Code != p.estado {
				t.Errorf("estado = %d, quiere %d", respuesta.Code, p.estado)
			}
			if diff := cmp.Diff(any(p.quiere), cuerpoDe(t, respuesta)); diff != "" {
				t.Errorf("cuerpo (-quiere +obtenido):\n%s", diff)
			}
		})
	}
	for _, secreto := range []string{"45678912", "70000001", "ana@correo.test", "987654321", "Quispe"} {
		if strings.Contains(registro.String(), secreto) {
			t.Errorf("los logs muestran %q: %s", secreto, registro.String())
		}
	}
}
