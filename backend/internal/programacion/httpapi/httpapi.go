// Package httpapi expone la administración de rutas, buses y salidas, solo para quien tiene el rol
// de administración.
package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	accesoaplicacion "github.com/andr2116d/puriy/backend/internal/acceso/aplicacion"
	accesodominio "github.com/andr2116d/puriy/backend/internal/acceso/dominio"
	accesohttp "github.com/andr2116d/puriy/backend/internal/acceso/httpapi"
	fotodominio "github.com/andr2116d/puriy/backend/internal/foto/dominio"
	"github.com/andr2116d/puriy/backend/internal/programacion/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/programacion/dominio"
)

// Un pedido de la administración trae, como mucho, 90 salidas con sus tarifas.
const maxCuerpo = 1 << 20

type Programacion interface {
	CambiarBus(ctx context.Context, quien string, salidaID, busID int64) error
	ProgramarRepetidas(ctx context.Context, quien string, programa aplicacion.Programa) ([]int64, error)
	Reprogramar(ctx context.Context, quien string, salidaID int64, saleEn time.Time) error
	CambiarTerminal(ctx context.Context, quien string, salidaID int64, orden int, terminalID int64) error
	Cancelar(ctx context.Context, quien string, salidaID int64) error
}

type Consulta interface {
	PrecioDeTramo(ctx context.Context, salidaID int64, tramo dominio.Tramo, tipoAsiento string) (int64, error)
	Salidas(ctx context.Context, limite int) ([]aplicacion.ResumenSalida, error)
}

type Carga interface {
	Cargar(ctx context.Context, quien string) (aplicacion.ResumenCarga, error)
}

type Fotos interface {
	PedirSubida(ctx context.Context, quien string, busID int64, tipoContenido string) (aplicacion.Subida, error)
}

// Servicios son los casos de uso que atiende la administración. Carga queda vacía en prod: ahí nadie
// puede cargar las rutas de ejemplo.
type Servicios struct {
	Programacion Programacion
	Consulta     Consulta
	Carga        Carga
	Fotos        Fotos
}

type manejador struct {
	Servicios
}

// Registrar agrega las rutas de administración al ruteador. Quien hace cada cambio sale siempre de
// la sesión, nunca del cuerpo del pedido.
func Registrar(ruteador *http.ServeMux, autorizacion *accesoaplicacion.Autorizacion, servicios Servicios) {
	m := manejador{Servicios: servicios}
	soloAdministracion := accesohttp.Exigir(autorizacion, accesodominio.Administracion)
	rutas := map[string]http.HandlerFunc{
		"GET /api/admin/salidas":                               m.salidas,
		"POST /api/admin/salidas/repetidas":                    m.programarRepetidas,
		"PUT /api/admin/salidas/{id}/bus":                      m.cambiarBus,
		"PUT /api/admin/salidas/{id}/hora":                     m.reprogramar,
		"PUT /api/admin/salidas/{id}/paradas/{orden}/terminal": m.cambiarTerminal,
		"POST /api/admin/salidas/{id}/cancelacion":             m.cancelar,
		"GET /api/admin/salidas/{id}/precio":                   m.precio,
		"POST /api/admin/buses/{id}/fotos":                     m.pedirSubida,
	}
	if servicios.Carga != nil {
		rutas["POST /api/admin/datos-iniciales"] = m.cargarDatosIniciales
	}
	for patron, manejar := range rutas {
		ruteador.Handle(patron, soloAdministracion(manejar))
	}
}

func quien(r *http.Request) string {
	identidad, _ := accesohttp.IdentidadDe(r.Context())
	return identidad.UsuarioID
}

func (m manejador) cargarDatosIniciales(w http.ResponseWriter, r *http.Request) {
	resumen, err := m.Carga.Cargar(r.Context(), quien(r))
	if err != nil {
		responderError(w, r, err)
		return
	}
	responder(w, r, http.StatusOK, struct {
		Rutas     int  `json:"rutas"`
		Buses     int  `json:"buses"`
		Salidas   int  `json:"salidas"`
		YaEstaban bool `json:"yaEstaban"`
	}{resumen.Rutas, resumen.Buses, resumen.Salidas, resumen.YaEstaban})
}

type resumenSalida struct {
	ID        int64     `json:"id"`
	Ruta      string    `json:"ruta"`
	Placa     string    `json:"placa"`
	SaleEn    time.Time `json:"saleEn"`
	LlegaEn   time.Time `json:"llegaEn"`
	Cancelada bool      `json:"cancelada"`
	Vendidos  int       `json:"vendidos"`
}

func (m manejador) salidas(w http.ResponseWriter, r *http.Request) {
	limite, err := strconv.Atoi(r.URL.Query().Get("limite"))
	if err != nil {
		limite = aplicacion.SalidasPorPagina
	}
	salidas, err := m.Consulta.Salidas(r.Context(), limite)
	if err != nil {
		responderError(w, r, err)
		return
	}
	respuesta := make([]resumenSalida, len(salidas))
	for i, s := range salidas {
		respuesta[i] = resumenSalida(s)
	}
	responder(w, r, http.StatusOK, respuesta)
}

type tarifa struct {
	Origen         int    `json:"origen"`
	Destino        int    `json:"destino"`
	TipoAsiento    string `json:"tipoAsiento"`
	PrecioCentimos int64  `json:"precioCentimos"`
}

func (m manejador) programarRepetidas(w http.ResponseWriter, r *http.Request) {
	var pedido struct {
		RutaID        int64     `json:"rutaId"`
		BusID         int64     `json:"busId"`
		PrimeraSalida time.Time `json:"primeraSalida"`
		Dias          int       `json:"dias"`
		Tarifas       []tarifa  `json:"tarifas"`
	}
	if !leer(w, r, &pedido) {
		return
	}
	tarifas := make([]dominio.Tarifa, len(pedido.Tarifas))
	for i, t := range pedido.Tarifas {
		tarifas[i] = dominio.Tarifa{Tramo: dominio.Tramo{Origen: t.Origen, Destino: t.Destino}, TipoAsiento: t.TipoAsiento, PrecioCentimos: t.PrecioCentimos}
	}
	programa := aplicacion.Programa{RutaID: pedido.RutaID, BusID: pedido.BusID, PrimeraSalida: pedido.PrimeraSalida, Dias: pedido.Dias, Tarifas: tarifas}
	ids, err := m.Programacion.ProgramarRepetidas(r.Context(), quien(r), programa)
	if err != nil {
		responderError(w, r, err)
		return
	}
	responder(w, r, http.StatusCreated, struct {
		IDs []int64 `json:"ids"`
	}{ids})
}

func (m manejador) cambiarBus(w http.ResponseWriter, r *http.Request) {
	salidaID, ok := idDeLaRuta(w, r)
	if !ok {
		return
	}
	var pedido struct {
		BusID int64 `json:"busId"`
	}
	if !leer(w, r, &pedido) {
		return
	}
	if pedido.BusID <= 0 {
		http.Error(w, "Falta el bus nuevo.", http.StatusBadRequest)
		return
	}
	if err := m.Programacion.CambiarBus(r.Context(), quien(r), salidaID, pedido.BusID); err != nil {
		responderError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (m manejador) reprogramar(w http.ResponseWriter, r *http.Request) {
	salidaID, ok := idDeLaRuta(w, r)
	if !ok {
		return
	}
	var pedido struct {
		SaleEn time.Time `json:"saleEn"`
	}
	if !leer(w, r, &pedido) {
		return
	}
	if err := m.Programacion.Reprogramar(r.Context(), quien(r), salidaID, pedido.SaleEn); err != nil {
		responderError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (m manejador) cambiarTerminal(w http.ResponseWriter, r *http.Request) {
	salidaID, ok := idDeLaRuta(w, r)
	if !ok {
		return
	}
	orden, err := strconv.Atoi(r.PathValue("orden"))
	if err != nil || orden < 1 {
		http.Error(w, "El número de la parada no es válido.", http.StatusBadRequest)
		return
	}
	var pedido struct {
		TerminalID int64 `json:"terminalId"`
	}
	if !leer(w, r, &pedido) {
		return
	}
	if pedido.TerminalID <= 0 {
		http.Error(w, "Falta la terminal nueva.", http.StatusBadRequest)
		return
	}
	if err := m.Programacion.CambiarTerminal(r.Context(), quien(r), salidaID, orden, pedido.TerminalID); err != nil {
		responderError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (m manejador) cancelar(w http.ResponseWriter, r *http.Request) {
	salidaID, ok := idDeLaRuta(w, r)
	if !ok {
		return
	}
	if err := m.Programacion.Cancelar(r.Context(), quien(r), salidaID); err != nil {
		responderError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (m manejador) precio(w http.ResponseWriter, r *http.Request) {
	salidaID, ok := idDeLaRuta(w, r)
	if !ok {
		return
	}
	consulta := r.URL.Query()
	origen, errOrigen := strconv.Atoi(consulta.Get("origen"))
	destino, errDestino := strconv.Atoi(consulta.Get("destino"))
	if errOrigen != nil || errDestino != nil {
		http.Error(w, "Faltan las paradas de origen y destino.", http.StatusBadRequest)
		return
	}
	precio, err := m.Consulta.PrecioDeTramo(r.Context(), salidaID, dominio.Tramo{Origen: origen, Destino: destino}, consulta.Get("tipoAsiento"))
	if err != nil {
		responderError(w, r, err)
		return
	}
	responder(w, r, http.StatusOK, struct {
		PrecioCentimos int64 `json:"precioCentimos"`
	}{precio})
}

func (m manejador) pedirSubida(w http.ResponseWriter, r *http.Request) {
	busID, ok := idDeLaRuta(w, r)
	if !ok {
		return
	}
	var pedido struct {
		TipoContenido string `json:"tipoContenido"`
	}
	if !leer(w, r, &pedido) {
		return
	}
	subida, err := m.Fotos.PedirSubida(r.Context(), quien(r), busID, pedido.TipoContenido)
	if err != nil {
		responderError(w, r, err)
		return
	}
	responder(w, r, http.StatusCreated, struct {
		URL   string `json:"url"`
		Clave string `json:"clave"`
	}{subida.URL, subida.Clave})
}

func idDeLaRuta(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		http.Error(w, "El número de la salida o del bus no es válido.", http.StatusBadRequest)
		return 0, false
	}
	return id, true
}

func leer(w http.ResponseWriter, r *http.Request, destino any) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxCuerpo)).Decode(destino); err != nil {
		http.Error(w, "El pedido no es un JSON válido.", http.StatusBadRequest)
		return false
	}
	return true
}

func responder(w http.ResponseWriter, r *http.Request, estado int, cuerpo any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(estado)
	if err := json.NewEncoder(w).Encode(cuerpo); err != nil {
		slog.ErrorContext(r.Context(), "falló la respuesta", "ruta", r.URL.Path, "error", err)
	}
}

// erroresConocidos dicen con qué código responde cada regla del negocio. El texto que sale es el de
// la regla, sin el detalle de dónde falló.
func erroresConocidos() []struct {
	err    error
	estado int
} {
	return []struct {
		err    error
		estado int
	}{
		{dominio.ErrNoExiste, http.StatusNotFound},
		{dominio.ErrSinTarifa, http.StatusNotFound},
		{dominio.ErrFaltanAsientosVendidos, http.StatusConflict},
		{dominio.ErrBusOcupado, http.StatusConflict},
		{dominio.ErrSalidaCancelada, http.StatusConflict},
		{dominio.ErrFueraDeLosNoventaDias, http.StatusUnprocessableEntity},
		{dominio.ErrSalidaPasada, http.StatusUnprocessableEntity},
		{dominio.ErrTarifaInvalida, http.StatusUnprocessableEntity},
		{dominio.ErrOtraCiudad, http.StatusUnprocessableEntity},
		{fotodominio.ErrFormatoNoSoportado, http.StatusUnsupportedMediaType},
	}
}

func responderError(w http.ResponseWriter, r *http.Request, err error) {
	for _, conocido := range erroresConocidos() {
		if errors.Is(err, conocido.err) {
			responder(w, r, conocido.estado, map[string]string{"error": conocido.err.Error()})
			return
		}
	}
	slog.ErrorContext(r.Context(), "falló la administración de salidas", "ruta", r.URL.Path, "error", err)
	responder(w, r, http.StatusInternalServerError, map[string]string{"error": http.StatusText(http.StatusInternalServerError)})
}
