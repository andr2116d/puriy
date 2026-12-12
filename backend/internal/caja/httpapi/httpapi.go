// Package httpapi expone la caja del turno solo al agente de ventas.
package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"time"

	acceso "github.com/andr2116d/puriy/backend/internal/acceso/aplicacion"
	accesodominio "github.com/andr2116d/puriy/backend/internal/acceso/dominio"
	accesohttp "github.com/andr2116d/puriy/backend/internal/acceso/httpapi"
	"github.com/andr2116d/puriy/backend/internal/caja/dominio"
)

const maximoCuerpo = 1024

type Caja interface {
	Lugares(ctx context.Context) ([]dominio.Lugar, error)
	Abierta(ctx context.Context, agente string) (dominio.Caja, error)
	Abrir(ctx context.Context, agente string, terminalID, inicialCentimos int64) (dominio.Caja, error)
	Cerrar(ctx context.Context, agente string, contado map[dominio.Medio]int64) (dominio.Cierre, error)
}

type manejador struct {
	caja      Caja
	origenWeb string
	ahora     func() time.Time
}

// Registrar recibe la dirección de la web, con la que se arma cada enlace de pago.
func Registrar(ruteador *http.ServeMux, autorizacion *acceso.Autorizacion, caja Caja, origenWeb string, ahora func() time.Time) {
	m := manejador{caja: caja, origenWeb: origenWeb, ahora: ahora}
	soloAgentes := accesohttp.Exigir(autorizacion, accesodominio.AgenteVentas)
	for ruta, funcion := range map[string]func(http.ResponseWriter, *http.Request, string){
		"GET /api/caja":            m.abierta,
		"GET /api/caja/terminales": m.lugares,
		"POST /api/caja":           m.abrir,
		"POST /api/caja/cierre":    m.cerrar,
	} {
		ruteador.Handle(ruta, soloAgentes(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Quién es el agente sale del token verificado, así nadie toca la caja de otro.
			quien, _ := accesohttp.IdentidadDe(r.Context())
			funcion(w, r, quien.UsuarioID)
		})))
	}
}

type lugar struct {
	ID     int64  `json:"id"`
	Nombre string `json:"nombre"`
	Ciudad string `json:"ciudad"`
}

type venta struct {
	Codigo        string        `json:"codigo"`
	Canal         dominio.Canal `json:"canal"`
	Medio         dominio.Medio `json:"medio"`
	MontoCentimos int64         `json:"montoCentimos"`
	HechaEn       time.Time     `json:"hechaEn"`
	Anulada       bool          `json:"anulada"`
}

// enlace lleva los segundos que le quedan, porque el reloj de la computadora puede estar mal. La
// dirección solo va en el que todavía se puede pagar.
type enlace struct {
	Estado            dominio.EstadoDeEnlace `json:"estado"`
	MontoCentimos     int64                  `json:"montoCentimos"`
	SegundosRestantes int                    `json:"segundosRestantes"`
	Codigo            string                 `json:"codigo,omitempty"`
	Direccion         string                 `json:"direccion,omitempty"`
}

type devolucion struct {
	Codigo        string    `json:"codigo"`
	MontoCentimos int64     `json:"montoCentimos"`
	HechaEn       time.Time `json:"hechaEn"`
}

type caja struct {
	Terminal        lugar                   `json:"terminal"`
	InicialCentimos int64                   `json:"inicialCentimos"`
	AbiertaEn       time.Time               `json:"abiertaEn"`
	Vendido         map[dominio.Medio]int64 `json:"vendido"`
	Ventas          []venta                 `json:"ventas"`
	Enlaces         []enlace                `json:"enlaces"`
	Devoluciones    []devolucion            `json:"devoluciones"`
}

type cuenta struct {
	Medio              dominio.Medio `json:"medio"`
	VendidoCentimos    int64         `json:"vendidoCentimos"`
	DevueltoCentimos   int64         `json:"devueltoCentimos"`
	EsperadoCentimos   int64         `json:"esperadoCentimos"`
	ContadoCentimos    int64         `json:"contadoCentimos"`
	DiferenciaCentimos int64         `json:"diferenciaCentimos"`
}

func (m manejador) aCaja(c dominio.Caja) caja {
	ahora := m.ahora()
	respuesta := caja{
		Terminal: lugar(c.Lugar), InicialCentimos: c.InicialCentimos, AbiertaEn: c.AbiertaEn,
		Vendido: map[dominio.Medio]int64{}, Ventas: make([]venta, len(c.Ventas)), Enlaces: make([]enlace, len(c.Enlaces)),
		Devoluciones: make([]devolucion, len(c.Devoluciones)),
	}
	for _, medio := range append(dominio.MediosDeCaja(), dominio.EnLinea) {
		respuesta.Vendido[medio] = c.Vendido(medio)
	}
	for i, v := range c.Ventas {
		respuesta.Ventas[i] = venta(v)
	}
	for i, d := range c.Devoluciones {
		respuesta.Devoluciones[i] = devolucion(d)
	}
	for i, e := range c.Enlaces {
		respuesta.Enlaces[i] = enlace{Estado: e.Estado(ahora), MontoCentimos: e.MontoCentimos, Codigo: e.Codigo}
		if respuesta.Enlaces[i].Estado == dominio.Pendiente {
			respuesta.Enlaces[i].SegundosRestantes = int(e.VenceEn.Sub(ahora).Seconds())
			respuesta.Enlaces[i].Direccion = dominio.Direccion(m.origenWeb, e.CompraID, e.Secreto)
		}
	}
	return respuesta
}

func (m manejador) abierta(w http.ResponseWriter, r *http.Request, agente string) {
	abierta, err := m.caja.Abierta(r.Context(), agente)
	if err != nil {
		responderError(w, r, err)
		return
	}
	responder(w, r, http.StatusOK, m.aCaja(abierta))
}

func (m manejador) lugares(w http.ResponseWriter, r *http.Request, _ string) {
	encontrados, err := m.caja.Lugares(r.Context())
	if err != nil {
		responderError(w, r, err)
		return
	}
	terminales := make([]lugar, len(encontrados))
	for i, l := range encontrados {
		terminales[i] = lugar(l)
	}
	responder(w, r, http.StatusOK, map[string]any{"terminales": terminales})
}

func (m manejador) abrir(w http.ResponseWriter, r *http.Request, agente string) {
	var cuerpo struct {
		TerminalID      int64  `json:"terminalId"`
		InicialCentimos *int64 `json:"inicialCentimos"`
	}
	if !leer(w, r, &cuerpo) || cuerpo.InicialCentimos == nil {
		responderError(w, r, dominio.ErrMontoInvalido)
		return
	}
	abierta, err := m.caja.Abrir(r.Context(), agente, cuerpo.TerminalID, *cuerpo.InicialCentimos)
	if err != nil {
		responderError(w, r, err)
		return
	}
	responder(w, r, http.StatusCreated, m.aCaja(abierta))
}

// cerrar pide lo contado de los tres medios, aunque sea cero: así un monto que no llegó no pasa por
// un faltante.
func (m manejador) cerrar(w http.ResponseWriter, r *http.Request, agente string) {
	var cuerpo struct {
		Efectivo *int64 `json:"efectivoCentimos"`
		Tarjeta  *int64 `json:"tarjetaCentimos"`
		Yape     *int64 `json:"yapeCentimos"`
	}
	if !leer(w, r, &cuerpo) || cuerpo.Efectivo == nil || cuerpo.Tarjeta == nil || cuerpo.Yape == nil {
		responderError(w, r, dominio.ErrMontoInvalido)
		return
	}
	cierre, err := m.caja.Cerrar(r.Context(), agente, map[dominio.Medio]int64{
		dominio.Efectivo: *cuerpo.Efectivo, dominio.Tarjeta: *cuerpo.Tarjeta, dominio.Yape: *cuerpo.Yape,
	})
	if err != nil {
		responderError(w, r, err)
		return
	}
	cuentas := make([]cuenta, len(cierre.Cuentas))
	for i, c := range cierre.Cuentas {
		cuentas[i] = cuenta{c.Medio, c.VendidoCentimos, c.DevueltoCentimos, c.EsperadoCentimos, c.ContadoCentimos, c.Diferencia()}
	}
	responder(w, r, http.StatusOK, map[string]any{
		"cerradaEn": cierre.CerradaEn, "cuentas": cuentas, "diferenciaCentimos": cierre.Diferencia(), "caja": m.aCaja(cierre.Caja),
	})
}

func leer(w http.ResponseWriter, r *http.Request, cuerpo any) bool {
	lector := json.NewDecoder(http.MaxBytesReader(w, r.Body, maximoCuerpo))
	lector.DisallowUnknownFields()
	return lector.Decode(cuerpo) == nil
}

func responderError(w http.ResponseWriter, r *http.Request, err error) {
	for _, regla := range []struct {
		err             error
		estado          int
		codigo, mensaje string
	}{
		{dominio.ErrSinCaja, http.StatusNotFound, "sin-caja", "Abre tu caja para empezar a vender."},
		{dominio.ErrCajaAbierta, http.StatusConflict, "caja-abierta", "Ya tienes una caja abierta."},
		{dominio.ErrTerminalNoExiste, http.StatusBadRequest, "terminal-no-existe", "Elige la terminal donde vendes."},
		{dominio.ErrMontoInvalido, http.StatusBadRequest, "monto-invalido", "Revisa los montos."},
	} {
		if errors.Is(err, regla.err) {
			responder(w, r, regla.estado, map[string]string{"error": regla.mensaje, "codigo": regla.codigo})
			return
		}
	}
	slog.ErrorContext(r.Context(), "falló la caja", "ruta", r.Pattern, "error", err)
	responder(w, r, http.StatusInternalServerError, map[string]string{"error": http.StatusText(http.StatusInternalServerError)})
}

func responder(w http.ResponseWriter, r *http.Request, estado int, cuerpo any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(estado)
	if err := json.NewEncoder(w).Encode(cuerpo); err != nil {
		slog.ErrorContext(r.Context(), "falló la respuesta", "ruta", r.Pattern, "error", err)
	}
}
