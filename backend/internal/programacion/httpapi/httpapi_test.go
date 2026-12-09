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

	accesoaplicacion "github.com/andr2116d/puriy/backend/internal/acceso/aplicacion"
	accesodominio "github.com/andr2116d/puriy/backend/internal/acceso/dominio"
	fotodominio "github.com/andr2116d/puriy/backend/internal/foto/dominio"
	"github.com/andr2116d/puriy/backend/internal/programacion/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/programacion/dominio"
	"github.com/andr2116d/puriy/backend/internal/programacion/httpapi"
)

type verificadorEnMemoria map[string]accesodominio.Identidad

func (v verificadorEnMemoria) Verificar(_ context.Context, token string) (accesodominio.Identidad, error) {
	identidad, ok := v[token]
	if !ok {
		return accesodominio.Identidad{}, accesodominio.ErrSinSesion
	}
	return identidad, nil
}

// servicioFalso anota lo que le piden y responde con err.
type servicioFalso struct {
	err      error
	quien    string
	programa aplicacion.Programa
	tramo    dominio.Tramo
	tipo     string
	saleEn   time.Time
	busID    int64
	limite   int
	parada   int
	terminal int64
}

func (s *servicioFalso) CambiarBus(_ context.Context, quien string, _, busID int64) error {
	s.quien, s.busID = quien, busID
	return s.err
}

func (s *servicioFalso) ProgramarRepetidas(_ context.Context, quien string, programa aplicacion.Programa) ([]int64, error) {
	s.quien, s.programa = quien, programa
	if s.err != nil {
		return nil, s.err
	}
	return []int64{1, 2, 3}, nil
}

func (s *servicioFalso) Reprogramar(_ context.Context, quien string, _ int64, saleEn time.Time) error {
	s.quien, s.saleEn = quien, saleEn
	return s.err
}

func (s *servicioFalso) CambiarTerminal(_ context.Context, quien string, _ int64, orden int, terminalID int64) error {
	s.quien, s.parada, s.terminal = quien, orden, terminalID
	return s.err
}

func (s *servicioFalso) Cancelar(_ context.Context, quien string, _ int64) error {
	s.quien = quien
	return s.err
}

func (s *servicioFalso) PrecioDeTramo(_ context.Context, _ int64, tramo dominio.Tramo, tipo string) (int64, error) {
	s.tramo, s.tipo = tramo, tipo
	return 4500, s.err
}

func (s *servicioFalso) Salidas(_ context.Context, limite int) ([]aplicacion.ResumenSalida, error) {
	s.limite = limite
	sale := time.Date(2027, 1, 10, 20, 0, 0, 0, time.UTC)
	return []aplicacion.ResumenSalida{{ID: 1, Ruta: "Lima - Tumbes", Placa: "PRY-001", SaleEn: sale, LlegaEn: sale.Add(21 * time.Hour), Vendidos: 2}}, s.err
}

func (s *servicioFalso) Cargar(_ context.Context, quien string) (aplicacion.ResumenCarga, error) {
	s.quien = quien
	return aplicacion.ResumenCarga{Rutas: 50, Buses: 50, Salidas: 350}, s.err
}

func (s *servicioFalso) PedirSubida(_ context.Context, quien string, busID int64, tipo string) (aplicacion.Subida, error) {
	s.quien, s.busID, s.tipo = quien, busID, tipo
	return aplicacion.Subida{URL: "https://medios.example/originales/buses/7/x.jpg", Clave: "originales/buses/7/x.jpg"}, s.err
}

func ruteador(servicio *servicioFalso) http.Handler {
	autorizacion := accesoaplicacion.NuevaAutorizacion(verificadorEnMemoria{
		"token-admin":      {UsuarioID: "admin-1", Rol: accesodominio.Administracion},
		"token-supervisor": {UsuarioID: "supervisor-1", Rol: accesodominio.Supervisor},
	})
	mux := http.NewServeMux()
	httpapi.Registrar(mux, autorizacion, httpapi.Servicios{Programacion: servicio, Consulta: servicio, Carga: servicio, Fotos: servicio})
	return mux
}

func pedir(t *testing.T, servicio *servicioFalso, metodo, ruta, token, cuerpo string) *httptest.ResponseRecorder {
	t.Helper()
	pedido := httptest.NewRequest(metodo, ruta, strings.NewReader(cuerpo))
	if token != "" {
		pedido.Header.Set("Authorization", "Bearer "+token)
	}
	respuesta := httptest.NewRecorder()
	ruteador(servicio).ServeHTTP(respuesta, pedido)
	return respuesta
}

func TestSoloAdministracion(t *testing.T) {
	rutas := []struct{ metodo, ruta string }{
		{http.MethodPost, "/api/admin/datos-iniciales"},
		{http.MethodGet, "/api/admin/salidas"},
		{http.MethodPost, "/api/admin/salidas/repetidas"},
		{http.MethodPut, "/api/admin/salidas/1/bus"},
		{http.MethodPut, "/api/admin/salidas/1/hora"},
		{http.MethodPut, "/api/admin/salidas/1/paradas/1/terminal"},
		{http.MethodPost, "/api/admin/salidas/1/cancelacion"},
		{http.MethodGet, "/api/admin/salidas/1/precio"},
		{http.MethodPost, "/api/admin/buses/1/fotos"},
	}
	for _, r := range rutas {
		t.Run(r.metodo+" "+r.ruta, func(t *testing.T) {
			if respuesta := pedir(t, &servicioFalso{}, r.metodo, r.ruta, "", ""); respuesta.Code != http.StatusUnauthorized {
				t.Errorf("sin token = %d, quiere 401", respuesta.Code)
			}
			if respuesta := pedir(t, &servicioFalso{}, r.metodo, r.ruta, "token-supervisor", ""); respuesta.Code != http.StatusForbidden {
				t.Errorf("con supervisor = %d, quiere 403", respuesta.Code)
			}
		})
	}
}

func TestCambiarBus(t *testing.T) {
	pruebas := []struct {
		nombre string
		cuerpo string
		err    error
		quiere int
	}{
		{nombre: "cambia y no devuelve nada", cuerpo: `{"busId": 30}`, quiere: http.StatusNoContent},
		{nombre: "un bus sin el asiento 40 vendido es un conflicto", cuerpo: `{"busId": 20}`, err: dominio.ErrFaltanAsientosVendidos, quiere: http.StatusConflict},
		{nombre: "un bus que ya sale a esa hora es un conflicto", cuerpo: `{"busId": 20}`, err: dominio.ErrBusOcupado, quiere: http.StatusConflict},
		{nombre: "una salida cancelada es un conflicto", cuerpo: `{"busId": 20}`, err: dominio.ErrSalidaCancelada, quiere: http.StatusConflict},
		{nombre: "algo que no existe", cuerpo: `{"busId": 99}`, err: dominio.ErrNoExiste, quiere: http.StatusNotFound},
		{nombre: "un cuerpo que no es JSON", cuerpo: `bus 30`, quiere: http.StatusBadRequest},
		{nombre: "sin bus", cuerpo: `{}`, quiere: http.StatusBadRequest},
		{nombre: "la base falla", cuerpo: `{"busId": 30}`, err: errors.New("base caída"), quiere: http.StatusInternalServerError},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			servicio := &servicioFalso{err: p.err}

			respuesta := pedir(t, servicio, http.MethodPut, "/api/admin/salidas/1/bus", "token-admin", p.cuerpo)

			if respuesta.Code != p.quiere {
				t.Errorf("PUT bus = %d %s, quiere %d", respuesta.Code, respuesta.Body, p.quiere)
			}
		})
	}

	t.Run("el cambio lo firma quien tiene la sesión", func(t *testing.T) {
		servicio := &servicioFalso{}
		pedir(t, servicio, http.MethodPut, "/api/admin/salidas/1/bus", "token-admin", `{"busId": 30, "hechoPor": "otro"}`)
		if servicio.quien != "admin-1" || servicio.busID != 30 {
			t.Errorf("CambiarBus(quien %q, bus %d), quiere admin-1 y 30", servicio.quien, servicio.busID)
		}
	})

	t.Run("el conflicto no muestra detalles internos", func(t *testing.T) {
		respuesta := pedir(t, &servicioFalso{err: errors.Join(dominio.ErrFaltanAsientosVendidos, errors.New("SQLSTATE 23P01"))}, http.MethodPut, "/api/admin/salidas/1/bus", "token-admin", `{"busId": 20}`)
		if strings.Contains(respuesta.Body.String(), "SQLSTATE") {
			t.Errorf("cuerpo = %s, quiere sin detalles de la base", respuesta.Body)
		}
	})
}

func TestCambiarTerminal(t *testing.T) {
	pruebas := []struct {
		nombre string
		ruta   string
		cuerpo string
		err    error
		quiere int
	}{
		{nombre: "cambia y no devuelve nada", ruta: "/api/admin/salidas/1/paradas/1/terminal", cuerpo: `{"terminalId": 3}`, quiere: http.StatusNoContent},
		{nombre: "una terminal de otra ciudad no se acepta", ruta: "/api/admin/salidas/1/paradas/1/terminal", cuerpo: `{"terminalId": 2}`, err: dominio.ErrOtraCiudad, quiere: http.StatusUnprocessableEntity},
		{nombre: "una salida cancelada es un conflicto", ruta: "/api/admin/salidas/1/paradas/1/terminal", cuerpo: `{"terminalId": 3}`, err: dominio.ErrSalidaCancelada, quiere: http.StatusConflict},
		{nombre: "una parada o terminal que no existe", ruta: "/api/admin/salidas/1/paradas/9/terminal", cuerpo: `{"terminalId": 3}`, err: dominio.ErrNoExiste, quiere: http.StatusNotFound},
		{nombre: "una parada que no es un número", ruta: "/api/admin/salidas/1/paradas/lima/terminal", cuerpo: `{"terminalId": 3}`, quiere: http.StatusBadRequest},
		{nombre: "la parada cero no existe en ninguna ruta", ruta: "/api/admin/salidas/1/paradas/0/terminal", cuerpo: `{"terminalId": 3}`, quiere: http.StatusBadRequest},
		{nombre: "sin terminal", ruta: "/api/admin/salidas/1/paradas/1/terminal", cuerpo: `{}`, quiere: http.StatusBadRequest},
		{nombre: "un cuerpo que no es JSON", ruta: "/api/admin/salidas/1/paradas/1/terminal", cuerpo: `norte`, quiere: http.StatusBadRequest},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			respuesta := pedir(t, &servicioFalso{err: p.err}, http.MethodPut, p.ruta, "token-admin", p.cuerpo)

			if respuesta.Code != p.quiere {
				t.Errorf("PUT %s = %d %s, quiere %d", p.ruta, respuesta.Code, respuesta.Body, p.quiere)
			}
		})
	}

	t.Run("el cambio lo firma quien tiene la sesión", func(t *testing.T) {
		servicio := &servicioFalso{}
		pedir(t, servicio, http.MethodPut, "/api/admin/salidas/1/paradas/2/terminal", "token-admin", `{"terminalId": 3, "hechoPor": "otro"}`)
		if servicio.quien != "admin-1" || servicio.parada != 2 || servicio.terminal != 3 {
			t.Errorf("CambiarTerminal(quien %q, parada %d, terminal %d), quiere admin-1, 2 y 3", servicio.quien, servicio.parada, servicio.terminal)
		}
	})
}

func TestProgramarRepetidas(t *testing.T) {
	cuerpo := `{"rutaId": 7, "busId": 10, "primeraSalida": "2027-01-10T20:00:00-05:00", "dias": 90,
		"tarifas": [{"origen": 2, "destino": 3, "tipoAsiento": "Cama 160°", "precioCentimos": 4500}]}`

	t.Run("crea las salidas y devuelve sus números", func(t *testing.T) {
		servicio := &servicioFalso{}

		respuesta := pedir(t, servicio, http.MethodPost, "/api/admin/salidas/repetidas", "token-admin", cuerpo)

		if respuesta.Code != http.StatusCreated || strings.TrimSpace(respuesta.Body.String()) != `{"ids":[1,2,3]}` {
			t.Errorf("POST repetidas = %d %s, quiere 201 con los ids", respuesta.Code, respuesta.Body)
		}
		lima := time.FixedZone("", -5*60*60)
		quiere := aplicacion.Programa{
			RutaID: 7, BusID: 10, PrimeraSalida: time.Date(2027, 1, 10, 20, 0, 0, 0, lima), Dias: 90,
			Tarifas: []dominio.Tarifa{{Tramo: dominio.Tramo{Origen: 2, Destino: 3}, TipoAsiento: "Cama 160°", PrecioCentimos: 4500}},
		}
		if diff := cmp.Diff(quiere, servicio.programa); diff != "" {
			t.Errorf("Programa (-quiere +obtenido):\n%s", diff)
		}
	})

	pruebas := []struct {
		nombre string
		err    error
		quiere int
	}{
		{nombre: "si una choca no se crea ninguna", err: dominio.ErrBusOcupado, quiere: http.StatusConflict},
		{nombre: "más de 90 días", err: dominio.ErrFueraDeLosNoventaDias, quiere: http.StatusUnprocessableEntity},
		{nombre: "una salida que ya pasó", err: dominio.ErrSalidaPasada, quiere: http.StatusUnprocessableEntity},
		{nombre: "una tarifa inválida", err: dominio.ErrTarifaInvalida, quiere: http.StatusUnprocessableEntity},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			if respuesta := pedir(t, &servicioFalso{err: p.err}, http.MethodPost, "/api/admin/salidas/repetidas", "token-admin", cuerpo); respuesta.Code != p.quiere {
				t.Errorf("POST repetidas = %d, quiere %d", respuesta.Code, p.quiere)
			}
		})
	}

	t.Run("una fecha sin zona horaria", func(t *testing.T) {
		respuesta := pedir(t, &servicioFalso{}, http.MethodPost, "/api/admin/salidas/repetidas", "token-admin", `{"rutaId": 7, "busId": 10, "primeraSalida": "2027-01-10 20:00", "dias": 1}`)
		if respuesta.Code != http.StatusBadRequest {
			t.Errorf("POST repetidas = %d, quiere 400", respuesta.Code)
		}
	})
}

func TestReprogramarYCancelar(t *testing.T) {
	t.Run("reprograma a la hora pedida", func(t *testing.T) {
		servicio := &servicioFalso{}

		respuesta := pedir(t, servicio, http.MethodPut, "/api/admin/salidas/1/hora", "token-admin", `{"saleEn": "2027-01-10T21:30:00Z"}`)

		if respuesta.Code != http.StatusNoContent || !servicio.saleEn.Equal(time.Date(2027, 1, 10, 21, 30, 0, 0, time.UTC)) {
			t.Errorf("PUT hora = %d con %v, quiere 204 y 21:30", respuesta.Code, servicio.saleEn)
		}
	})

	t.Run("cancela", func(t *testing.T) {
		servicio := &servicioFalso{}
		if respuesta := pedir(t, servicio, http.MethodPost, "/api/admin/salidas/1/cancelacion", "token-admin", ""); respuesta.Code != http.StatusNoContent || servicio.quien != "admin-1" {
			t.Errorf("POST cancelación = %d por %q, quiere 204 por admin-1", respuesta.Code, servicio.quien)
		}
	})

	t.Run("una salida que no es un número", func(t *testing.T) {
		respuesta := pedir(t, &servicioFalso{}, http.MethodPost, "/api/admin/salidas/uno/cancelacion", "token-admin", "")
		if respuesta.Code != http.StatusBadRequest || strings.TrimSpace(respuesta.Body.String()) != "El número de la salida o del bus no es válido." {
			t.Errorf("POST cancelación = %d %q, quiere 400 con el aviso de que el número no es válido", respuesta.Code, respuesta.Body)
		}
	})
}

func TestPrecio(t *testing.T) {
	t.Run("el tramo cuesta lo que dice su tarifa", func(t *testing.T) {
		servicio := &servicioFalso{}

		respuesta := pedir(t, servicio, http.MethodGet, "/api/admin/salidas/1/precio?origen=2&destino=3&tipoAsiento=Cama+160%C2%B0", "token-admin", "")

		if respuesta.Code != http.StatusOK || strings.TrimSpace(respuesta.Body.String()) != `{"precioCentimos":4500}` {
			t.Errorf("GET precio = %d %s, quiere 200 con 4500", respuesta.Code, respuesta.Body)
		}
		if servicio.tramo != (dominio.Tramo{Origen: 2, Destino: 3}) || servicio.tipo != "Cama 160°" {
			t.Errorf("PrecioDeTramo(%v, %q), quiere 2-3 en Cama 160°", servicio.tramo, servicio.tipo)
		}
	})

	t.Run("un tramo sin tarifa", func(t *testing.T) {
		if respuesta := pedir(t, &servicioFalso{err: dominio.ErrSinTarifa}, http.MethodGet, "/api/admin/salidas/1/precio?origen=2&destino=4&tipoAsiento=Semicama", "token-admin", ""); respuesta.Code != http.StatusNotFound {
			t.Errorf("GET precio = %d, quiere 404", respuesta.Code)
		}
	})

	t.Run("sin paradas", func(t *testing.T) {
		if respuesta := pedir(t, &servicioFalso{}, http.MethodGet, "/api/admin/salidas/1/precio?tipoAsiento=Semicama", "token-admin", ""); respuesta.Code != http.StatusBadRequest {
			t.Errorf("GET precio = %d, quiere 400", respuesta.Code)
		}
	})
}

func TestSalidas(t *testing.T) {
	servicio := &servicioFalso{}

	respuesta := pedir(t, servicio, http.MethodGet, "/api/admin/salidas?limite=10", "token-admin", "")

	if respuesta.Code != http.StatusOK || servicio.limite != 10 {
		t.Fatalf("GET salidas = %d con límite %d, quiere 200 y 10", respuesta.Code, servicio.limite)
	}
	var salidas []map[string]any
	if err := json.NewDecoder(respuesta.Body).Decode(&salidas); err != nil {
		t.Fatalf("leer las salidas: %v", err)
	}
	quiere := []map[string]any{{
		"id": float64(1), "ruta": "Lima - Tumbes", "placa": "PRY-001", "saleEn": "2027-01-10T20:00:00Z",
		"llegaEn": "2027-01-11T17:00:00Z", "cancelada": false, "vendidos": float64(2),
	}}
	if diff := cmp.Diff(quiere, salidas); diff != "" {
		t.Errorf("salidas (-quiere +obtenido):\n%s", diff)
	}
}

func TestCargarDatosIniciales(t *testing.T) {
	t.Run("carga los datos de ejemplo", func(t *testing.T) {
		servicio := &servicioFalso{}

		respuesta := pedir(t, servicio, http.MethodPost, "/api/admin/datos-iniciales", "token-admin", "")

		quiere := `{"rutas":50,"buses":50,"salidas":350,"yaEstaban":false}`
		if respuesta.Code != http.StatusOK || strings.TrimSpace(respuesta.Body.String()) != quiere || servicio.quien != "admin-1" {
			t.Errorf("POST datos-iniciales = %d %s por %q, quiere 200 %s por admin-1", respuesta.Code, respuesta.Body, servicio.quien, quiere)
		}
	})

	t.Run("en un entorno sin datos de ejemplo la ruta no existe", func(t *testing.T) {
		autorizacion := accesoaplicacion.NuevaAutorizacion(verificadorEnMemoria{
			"token-admin": {UsuarioID: "admin-1", Rol: accesodominio.Administracion},
		})
		servicio := &servicioFalso{}
		mux := http.NewServeMux()
		httpapi.Registrar(mux, autorizacion, httpapi.Servicios{Programacion: servicio, Consulta: servicio, Fotos: servicio})
		pedido := httptest.NewRequest(http.MethodPost, "/api/admin/datos-iniciales", nil)
		pedido.Header.Set("Authorization", "Bearer token-admin")
		respuesta := httptest.NewRecorder()

		mux.ServeHTTP(respuesta, pedido)

		if respuesta.Code != http.StatusNotFound {
			t.Errorf("POST datos-iniciales sin carga = %d, quiere 404: en prod nadie puede cargar rutas de ejemplo", respuesta.Code)
		}
	})
}

func TestPedirSubidaDeFoto(t *testing.T) {
	t.Run("devuelve el enlace firmado", func(t *testing.T) {
		servicio := &servicioFalso{}

		respuesta := pedir(t, servicio, http.MethodPost, "/api/admin/buses/7/fotos", "token-admin", `{"tipoContenido": "image/jpeg"}`)

		quiere := `{"url":"https://medios.example/originales/buses/7/x.jpg","clave":"originales/buses/7/x.jpg"}`
		if respuesta.Code != http.StatusCreated || strings.TrimSpace(respuesta.Body.String()) != quiere || servicio.busID != 7 {
			t.Errorf("POST fotos = %d %s del bus %d, quiere 201 %s del bus 7", respuesta.Code, respuesta.Body, servicio.busID, quiere)
		}
	})

	t.Run("un formato que no es JPEG ni PNG", func(t *testing.T) {
		if respuesta := pedir(t, &servicioFalso{err: fotodominio.ErrFormatoNoSoportado}, http.MethodPost, "/api/admin/buses/7/fotos", "token-admin", `{"tipoContenido": "image/gif"}`); respuesta.Code != http.StatusUnsupportedMediaType {
			t.Errorf("POST fotos = %d, quiere 415", respuesta.Code)
		}
	})
}
