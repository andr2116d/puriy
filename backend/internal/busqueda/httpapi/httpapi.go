// Package httpapi expone la búsqueda de viajes a cualquiera, con o sin sesión.
package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/andr2116d/puriy/backend/internal/busqueda/dominio"
)

// CloudFront guarda la lista de ciudades una hora, así casi nunca llega a la API.
const cacheCiudades = "public, max-age=3600"

type Buscador interface {
	Buscar(ctx context.Context, origen, destino, fecha string) (dominio.Resultado, error)
	Ciudades(ctx context.Context) ([]string, error)
}

type Eleccion interface {
	Servicios(ctx context.Context, salidaID int64, sube, baja int) (dominio.DetalleViaje, error)
}

type Ficha interface {
	Ficha(ctx context.Context, salidaID int64, sube, baja int) (dominio.FichaDelViaje, error)
}

// Servicios son los casos de uso que el pasajero usa sin iniciar sesión.
type Servicios struct {
	Buscador Buscador
	Eleccion Eleccion
	Ficha    Ficha
}

type manejador struct {
	Servicios
}

func Registrar(ruteador *http.ServeMux, servicios Servicios) {
	m := manejador{Servicios: servicios}
	ruteador.HandleFunc("GET /api/ciudades", m.ciudades)
	ruteador.HandleFunc("GET /api/viajes", m.viajes)
	ruteador.HandleFunc("GET /api/viajes/{salida}/servicios", m.servicios)
	ruteador.HandleFunc("GET /api/viajes/{salida}/ficha", m.ficha)
}

func (m manejador) ciudades(w http.ResponseWriter, r *http.Request) {
	ciudades, err := m.Buscador.Ciudades(r.Context())
	if err != nil {
		responderError(w, r, err)
		return
	}
	// Sin ciudades el entorno todavía no tiene rutas: la lista no se guarda, así aparecen en el
	// buscador apenas administración las carga.
	if len(ciudades) == 0 {
		w.Header().Set("Cache-Control", "no-store")
		responder(w, r, http.StatusOK, []string{})
		return
	}
	w.Header().Set("Cache-Control", cacheCiudades)
	responder(w, r, http.StatusOK, ciudades)
}

type parada struct {
	Orden    int       `json:"orden"`
	Ciudad   string    `json:"ciudad"`
	Terminal string    `json:"terminal"`
	Hora     time.Time `json:"hora"`
}

type servicio struct {
	TipoAsiento    string `json:"tipoAsiento"`
	PrecioCentimos int64  `json:"precioCentimos"`
}

type viaje struct {
	SalidaID            int64      `json:"salidaId"`
	Sube                parada     `json:"sube"`
	Baja                parada     `json:"baja"`
	DuracionMinutos     int        `json:"duracionMinutos"`
	PrecioDesdeCentimos int64      `json:"precioDesdeCentimos"`
	Servicios           []servicio `json:"servicios"`
	AsientosLibres      int        `json:"asientosLibres"`
}

type conexion struct {
	Primero             viaje `json:"primero"`
	Segundo             viaje `json:"segundo"`
	EsperaMinutos       int   `json:"esperaMinutos"`
	DuracionMinutos     int   `json:"duracionMinutos"`
	PrecioDesdeCentimos int64 `json:"precioDesdeCentimos"`
}

type resultado struct {
	Viajes     []viaje    `json:"viajes"`
	Conexiones []conexion `json:"conexiones"`
}

func (m manejador) viajes(w http.ResponseWriter, r *http.Request) {
	consulta := r.URL.Query()
	encontrado, err := m.Buscador.Buscar(r.Context(), consulta.Get("origen"), consulta.Get("destino"), consulta.Get("fecha"))
	if err != nil {
		responderError(w, r, err)
		return
	}
	respuesta := resultado{
		Viajes:     make([]viaje, len(encontrado.Viajes)),
		Conexiones: make([]conexion, len(encontrado.Conexiones)),
	}
	for i, v := range encontrado.Viajes {
		respuesta.Viajes[i] = aViaje(v)
	}
	for i, c := range encontrado.Conexiones {
		respuesta.Conexiones[i] = conexion{
			Primero:             aViaje(c.Primero),
			Segundo:             aViaje(c.Segundo),
			EsperaMinutos:       int(c.Espera().Minutes()),
			DuracionMinutos:     int(c.Duracion().Minutes()),
			PrecioDesdeCentimos: c.PrecioDesde(),
		}
	}
	responder(w, r, http.StatusOK, respuesta)
}

func aViaje(v dominio.Viaje) viaje {
	servicios := make([]servicio, len(v.Servicios))
	for i, s := range v.Servicios {
		servicios[i] = servicio(s)
	}
	return viaje{
		SalidaID:            v.SalidaID,
		Sube:                parada(v.Sube),
		Baja:                parada(v.Baja),
		DuracionMinutos:     int(v.Duracion().Minutes()),
		PrecioDesdeCentimos: v.PrecioDesde(),
		Servicios:           servicios,
		AsientosLibres:      v.AsientosLibres,
	}
}

func responder(w http.ResponseWriter, r *http.Request, estado int, cuerpo any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(estado)
	if err := json.NewEncoder(w).Encode(cuerpo); err != nil {
		slog.ErrorContext(r.Context(), "falló la respuesta", "ruta", r.URL.Path, "error", err)
	}
}

type rechazo struct {
	estado  int
	mensaje string
}

// rechazos son lo que ve el pasajero cuando su búsqueda no es válida o el viaje no se puede elegir.
func rechazos() map[error]rechazo {
	return map[error]rechazo{
		dominio.ErrFaltaCiudad:       {http.StatusBadRequest, "Elige el origen y el destino."},
		dominio.ErrCiudadInvalida:    {http.StatusBadRequest, "No tenemos terminal en esa ciudad."},
		dominio.ErrMismaCiudad:       {http.StatusBadRequest, "El origen y el destino deben ser distintos."},
		dominio.ErrFechaInvalida:     {http.StatusBadRequest, "La fecha no es válida."},
		dominio.ErrFechaPasada:       {http.StatusBadRequest, "Elige una fecha desde hoy."},
		dominio.ErrFechaLejana:       {http.StatusBadRequest, fmt.Sprintf("Elige una fecha dentro de los próximos %d días.", dominio.DiasHaciaAdelante)},
		dominio.ErrViajeNoEncontrado: {http.StatusNotFound, "No encontramos ese viaje. Vuelve a buscar."},
		dominio.ErrVentaCerrada:      {http.StatusConflict, "Este viaje ya no está a la venta. Elige otro horario."},
	}
}

// responderError no deja que CloudFront ni el navegador guarden un error, porque la lista de
// ciudades se guarda una hora.
func responderError(w http.ResponseWriter, r *http.Request, err error) {
	w.Header().Set("Cache-Control", "no-store")
	for regla, rechazo := range rechazos() {
		if errors.Is(err, regla) {
			responder(w, r, rechazo.estado, map[string]string{"error": rechazo.mensaje})
			return
		}
	}
	slog.ErrorContext(r.Context(), "falló la búsqueda de viajes", "ruta", r.URL.Path, "error", err)
	responder(w, r, http.StatusInternalServerError, map[string]string{"error": http.StatusText(http.StatusInternalServerError)})
}
