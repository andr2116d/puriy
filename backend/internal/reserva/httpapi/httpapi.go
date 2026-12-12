// Package httpapi expone el mapa de asientos y los apartados, con o sin cuenta.
package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"slices"
	"strconv"
	"time"

	acceso "github.com/andr2116d/puriy/backend/internal/acceso/aplicacion"
	accesodominio "github.com/andr2116d/puriy/backend/internal/acceso/dominio"
	accesohttp "github.com/andr2116d/puriy/backend/internal/acceso/httpapi"
	caja "github.com/andr2116d/puriy/backend/internal/caja/dominio"
	programacion "github.com/andr2116d/puriy/backend/internal/programacion/dominio"
	"github.com/andr2116d/puriy/backend/internal/reserva/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

const (
	// cabeceraSesion identifica el navegador de quien compra sin cuenta, para que solo él vea y
	// cambie su compra.
	cabeceraSesion = "X-Sesion-Compra"
	minimoSesion   = 32
	maximoSesion   = 64
	maximoCuerpo   = 4 * 1024
)

type Apartados interface {
	Mapa(ctx context.Context, salidaID int64, tramo programacion.Tramo, compraID string) (dominio.Mapa, error)
	Apartar(ctx context.Context, pedido aplicacion.Pedido) (dominio.Compra, error)
	Soltar(ctx context.Context, compraID, titular string, asiento int) error
	Compra(ctx context.Context, compraID, titular string) (dominio.Compra, error)
}

// Servicios son los casos de uso que atienden estas rutas.
type Servicios struct {
	Apartados   Apartados
	Datos       Datos
	Pagos       Pagos
	Anulaciones Anulaciones
	Escaneos    Escaneos
	Consultas   Consultas
	Viajes      Viajes
	Descargas   Descargas
	Resumen     Resumen
	Pasajeros   Pasajeros
	Mostrador   Mostrador
}

type manejador struct {
	apartados   Apartados
	datos       Datos
	pagos       Pagos
	ahora       func() time.Time
	anulaciones Anulaciones
	escaneos    Escaneos
	consultas   Consultas
	viajes      Viajes
	descargas   Descargas
	resumen     Resumen
	pasajeros   Pasajeros
	mostrador   Mostrador
	// proxies son los saltos de confianza de X-Forwarded-For, con los que «Mis compras» cuenta los
	// intentos de cada conexión.
	proxies int
}

func Registrar(ruteador *http.ServeMux, autorizacion *acceso.Autorizacion, servicios Servicios, proxiesConfiables int, ahora func() time.Time) {
	m := manejador{apartados: servicios.Apartados, datos: servicios.Datos, pagos: servicios.Pagos, anulaciones: servicios.Anulaciones, escaneos: servicios.Escaneos, consultas: servicios.Consultas, viajes: servicios.Viajes, descargas: servicios.Descargas, resumen: servicios.Resumen, pasajeros: servicios.Pasajeros, mostrador: servicios.Mostrador, proxies: proxiesConfiables, ahora: ahora}
	admitir := accesohttp.Admitir(autorizacion)
	for ruta, funcion := range map[string]http.HandlerFunc{
		"GET /api/salidas/{salida}/asientos":              m.mapa,
		"POST /api/salidas/{salida}/apartados":            m.apartar,
		"GET /api/compras/{compra}":                       m.compra,
		"DELETE /api/compras/{compra}/asientos/{asiento}": m.soltar,
		"PUT /api/compras/{compra}/pasajeros":             m.guardarViajeros,
		"GET /api/compras/{compra}/pago":                  m.resumenDePago,
		"POST /api/compras/{compra}/pago":                 m.pagar,
		"POST /api/mis-compras":                           m.buscarCompra,
		"POST /api/mis-compras/descarga":                  m.descargarSinCuenta,
	} {
		ruteador.Handle(ruta, admitir(funcion))
	}

	// Buscar y anular una venta es solo del supervisor; el 2FA de su grupo lo exige Cognito, no estas rutas.
	ruteador.Handle("GET /api/ventas/{codigo}", accesohttp.Exigir(autorizacion, accesodominio.Supervisor)(http.HandlerFunc(m.buscarVenta)))
	ruteador.Handle("POST /api/ventas/{venta}/anulacion", accesohttp.Exigir(autorizacion, accesodominio.Supervisor)(http.HandlerFunc(m.anular)))

	// Cobrar en la terminal o por teléfono es solo del agente de ventas. El mapa y los apartados son los
	// mismos de la web, así todos los canales siguen las mismas reglas.
	ruteador.Handle("POST /api/compras/{compra}/venta", accesohttp.Exigir(autorizacion, accesodominio.AgenteVentas)(http.HandlerFunc(m.vender)))

	ruteador.Handle("POST /api/compras/{compra}/enlace", accesohttp.Exigir(autorizacion, accesodominio.AgenteVentas)(http.HandlerFunc(m.enlazar)))

	// Embarcar es solo del agente de embarque; escanea a nombre de quien tiene la sesión.
	ruteador.Handle("POST /api/salidas/{salida}/embarques", accesohttp.Exigir(autorizacion, accesodominio.AgenteEmbarque)(http.HandlerFunc(m.embarcar)))

	// Mis viajes es de cualquier cuenta con sesión; quien compró sin cuenta no lo tiene.
	ruteador.Handle("GET /api/mis-viajes", accesohttp.Exigir(autorizacion, accesodominio.TodosLosRoles()...)(m.medirPanel(m.misViajes)))

	ruteador.Handle("GET /api/mis-viajes/{codigo}", accesohttp.Exigir(autorizacion, accesodominio.TodosLosRoles()...)(http.HandlerFunc(m.unViaje)))

	ruteador.Handle("GET /api/mis-viajes/{codigo}/descarga", accesohttp.Exigir(autorizacion, accesodominio.TodosLosRoles()...)(http.HandlerFunc(m.descargarDeCuenta)))

	// El resumen va aparte del boleto: la ruta literal gana a /{codigo}.
	ruteador.Handle("GET /api/mis-viajes/resumen", accesohttp.Exigir(autorizacion, accesodominio.TodosLosRoles()...)(m.medirPanel(m.miResumen)))

	// Los pasajeros frecuentes llenan el formulario de una compra nueva.
	ruteador.Handle("GET /api/mis-pasajeros", accesohttp.Exigir(autorizacion, accesodominio.TodosLosRoles()...)(http.HandlerFunc(m.misPasajeros)))
}

type asiento struct {
	Numero         int            `json:"numero"`
	Piso           int            `json:"piso"`
	Fila           int            `json:"fila"`
	Columna        int            `json:"columna"`
	TipoAsiento    string         `json:"tipoAsiento"`
	Preferencial   bool           `json:"preferencial"`
	PrecioCentimos int64          `json:"precioCentimos"`
	Estado         dominio.Estado `json:"estado"`
}

type apartado struct {
	Numero               int  `json:"numero"`
	NecesitaPreferencial bool `json:"necesitaPreferencial"`
}

// compra lleva los segundos que le quedan y no la hora en que vence, porque el reloj del celular
// puede estar mal. Dice también su viaje, porque quien abre un enlace de pago no lo buscó antes.
type compra struct {
	ID                string     `json:"id"`
	SalidaID          int64      `json:"salidaId"`
	Origen            int        `json:"origen"`
	Destino           int        `json:"destino"`
	SegundosRestantes int        `json:"segundosRestantes"`
	Asientos          []apartado `json:"asientos"`
}

func (m manejador) mapa(w http.ResponseWriter, r *http.Request) {
	consulta := r.URL.Query()
	salida, errSalida := strconv.ParseInt(r.PathValue("salida"), 10, 64)
	origen, errOrigen := strconv.Atoi(consulta.Get("origen"))
	destino, errDestino := strconv.Atoi(consulta.Get("destino"))
	if errors.Join(errSalida, errOrigen, errDestino) != nil || origen < 1 || destino <= origen {
		pedidoInvalido(w, r)
		return
	}
	mapa, err := m.apartados.Mapa(r.Context(), salida, programacion.Tramo{Origen: origen, Destino: destino}, consulta.Get("compra"))
	if err != nil {
		responderError(w, r, err)
		return
	}
	asientos := make([]asiento, len(mapa.Asientos))
	for i, a := range mapa.Asientos {
		asientos[i] = asiento(a)
	}
	responder(w, r, http.StatusOK, map[string]any{"asientos": asientos})
}

func (m manejador) apartar(w http.ResponseWriter, r *http.Request) {
	var cuerpo struct {
		Origen               int    `json:"origen"`
		Destino              int    `json:"destino"`
		Compra               string `json:"compra"`
		Asiento              int    `json:"asiento"`
		NecesitaPreferencial bool   `json:"necesitaPreferencial"`
	}
	salida, errSalida := strconv.ParseInt(r.PathValue("salida"), 10, 64)
	errCuerpo := json.NewDecoder(http.MaxBytesReader(w, r.Body, maximoCuerpo)).Decode(&cuerpo)
	titular, ok := titularDe(r)
	if !ok || errors.Join(errSalida, errCuerpo) != nil || cuerpo.Origen < 1 || cuerpo.Destino <= cuerpo.Origen {
		pedidoInvalido(w, r)
		return
	}
	creada, err := m.apartados.Apartar(r.Context(), aplicacion.Pedido{
		SalidaID:             salida,
		Tramo:                programacion.Tramo{Origen: cuerpo.Origen, Destino: cuerpo.Destino},
		CompraID:             cuerpo.Compra,
		Titular:              titular,
		Asiento:              cuerpo.Asiento,
		NecesitaPreferencial: cuerpo.NecesitaPreferencial,
	})
	if err != nil {
		responderError(w, r, err)
		return
	}
	responder(w, r, http.StatusCreated, m.aCompra(creada))
}

func (m manejador) compra(w http.ResponseWriter, r *http.Request) {
	titular, ok := titularDe(r)
	if !ok {
		pedidoInvalido(w, r)
		return
	}
	encontrada, err := m.apartados.Compra(r.Context(), r.PathValue("compra"), titular)
	if err == nil && !encontrada.Vigente(m.ahora()) {
		err = dominio.ErrCompraVencida
	}
	if err != nil {
		responderError(w, r, err)
		return
	}
	responder(w, r, http.StatusOK, m.aCompra(encontrada))
}

func (m manejador) soltar(w http.ResponseWriter, r *http.Request) {
	titular, ok := titularDe(r)
	numero, err := strconv.Atoi(r.PathValue("asiento"))
	if !ok || err != nil {
		pedidoInvalido(w, r)
		return
	}
	if err := m.apartados.Soltar(r.Context(), r.PathValue("compra"), titular, numero); err != nil {
		responderError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (m manejador) aCompra(c dominio.Compra) compra {
	asientos := make([]apartado, len(c.Asientos))
	for i, a := range c.Asientos {
		asientos[i] = apartado{Numero: a.Asiento, NecesitaPreferencial: a.NecesitaPreferencial}
	}
	return compra{ID: c.ID, SalidaID: c.SalidaID, Origen: c.Tramo.Origen, Destino: c.Tramo.Destino, SegundosRestantes: int(c.VenceEn.Sub(m.ahora()).Seconds()), Asientos: asientos}
}

// titularDe es la cuenta de quien tiene sesión o, sin ella, su navegador.
func titularDe(r *http.Request) (string, bool) {
	if identidad, ok := accesohttp.IdentidadDe(r.Context()); ok {
		return dominio.TitularDeCuenta(identidad.UsuarioID), true
	}
	sesion := r.Header.Get(cabeceraSesion)
	if len(sesion) < minimoSesion || len(sesion) > maximoSesion {
		return "", false
	}
	return dominio.TitularDeNavegador(sesion), true
}

type rechazo struct {
	regla   error
	estado  int
	codigo  string
	mensaje string
}

// rechazos son las reglas que el pasajero puede encontrar; la web decide por el código, no por el
// texto.
func rechazos() []rechazo {
	const liberados = "Tus asientos se liberaron. Elígelos de nuevo."
	return []rechazo{
		{dominio.ErrAsientoOcupado, http.StatusConflict, "asiento-ocupado", "Ese asiento acaba de ocuparse. Elige otro."},
		{dominio.ErrDemasiadosAsientos, http.StatusBadRequest, "demasiados-asientos", "Puedes elegir hasta 5 asientos por compra."},
		{dominio.ErrArchivoNoExiste, http.StatusNotFound, "archivo-no-existe", "No encontramos ese archivo."},
		{dominio.ErrArchivoEnPreparacion, http.StatusConflict, "archivo-en-preparacion", "Todavía se está preparando. Inténtalo de nuevo en unos minutos."},
		{dominio.ErrDemasiadosIntentos, http.StatusTooManyRequests, "demasiados-intentos", "Hiciste muchos intentos. Vuelve a buscar tu compra en 15 minutos."},
		{dominio.ErrDemasiadasCompras, http.StatusTooManyRequests, "demasiadas-compras", "Ya tienes 2 compras con asientos apartados. Termina o suelta una para seguir."},
		{dominio.ErrCompraVencida, http.StatusConflict, "compra-vencida", liberados},
		{dominio.ErrCompraNoExiste, http.StatusNotFound, "compra-vencida", liberados},
		{dominio.ErrCompraDeOtroViaje, http.StatusConflict, "otro-viaje", "Esa compra es de otro viaje."},
		{dominio.ErrSoloPreferencial, http.StatusBadRequest, "solo-preferencial", "Es un asiento preferencial: indica que el pasajero lo necesita."},
		{dominio.ErrViajeNoDisponible, http.StatusNotFound, "viaje-no-disponible", "Este viaje ya no está a la venta."},
		{dominio.ErrAsientoNoExiste, http.StatusNotFound, "asiento-no-existe", "Ese asiento no está a la venta en este viaje."},
		{dominio.ErrPagoEnCurso, http.StatusConflict, "pago-en-curso", "Tu pago se está procesando. Espera unos segundos."},
		{dominio.ErrFaltanDatos, http.StatusConflict, "faltan-datos", "Completa los datos de los pasajeros antes de pagar."},
		{dominio.ErrMontoDistinto, http.StatusConflict, "monto-distinto", "El total cambió. Revisa el monto antes de cobrar."},
		{caja.ErrSinCaja, http.StatusConflict, "sin-caja", "Abre tu caja para empezar a vender."},
		{caja.ErrMontoInvalido, http.StatusBadRequest, "medio-invalido", "Elige efectivo, tarjeta o Yape."},
		{dominio.ErrPagoDevuelto, http.StatusConflict, "pago-devuelto", "El asiento ya no estaba disponible. Te devolvimos el dinero."},
		{dominio.ErrDocumentoRepetido, http.StatusConflict, "documento-repetido", "Esta persona ya tiene un asiento en este viaje."},
		{dominio.ErrFaltaMotivo, http.StatusBadRequest, "falta-motivo", "Escribe el motivo de la anulación."},
		{dominio.ErrMotivoLargo, http.StatusBadRequest, "motivo-largo", "Resume el motivo en 80 caracteres o menos."},
		{dominio.ErrSinEfectivo, http.StatusConflict, "sin-efectivo", "Ninguna caja abierta de esa terminal tiene el efectivo por devolver. Pide que abran una con ese monto e inténtalo otra vez."},
		{dominio.ErrYaEmbarco, http.StatusConflict, "ya-embarco", "El pasajero ya embarcó."},
		{dominio.ErrVentaAnulada, http.StatusConflict, "venta-anulada", "La venta ya está anulada."},
		{dominio.ErrVentaNoExiste, http.StatusNotFound, "venta-no-existe", "La venta no existe."},
		{dominio.ErrCodigoInvalido, http.StatusBadRequest, "codigo-invalido", "El código del boleto no es válido."},
		{dominio.ErrBoletoNoExiste, http.StatusNotFound, "boleto-no-existe", "No encontramos ese boleto."},
		{dominio.ErrOtraSalida, http.StatusConflict, "otra-salida", "Este boleto es de otra salida."},
		{dominio.ErrBoletoAnulado, http.StatusConflict, "boleto-anulado", "Este boleto fue anulado."},
		{dominio.ErrBoletoYaUsado, http.StatusConflict, "boleto-usado", "Este boleto ya se usó."},
		{dominio.ErrEmbarqueCerrado, http.StatusConflict, "embarque-cerrado", "El embarque de esta salida ya se cerró."},
		{dominio.ErrCompraNoEncontrada, http.StatusNotFound, "compra-no-encontrada", "No encontramos una compra con ese código y documento. Revisa los dos e inténtalo otra vez."},
		{dominio.ErrConsultaInvalida, http.StatusBadRequest, "consulta-invalida", "Esa lista de viajes no existe."},
	}
}

// esRegla dice si el error es una regla del negocio y no una falla.
func esRegla(err error) bool {
	var (
		rechazado dominio.PagoRechazado
		invalido  dominio.DatoInvalido
	)
	return errors.As(err, &rechazado) || errors.As(err, &invalido) ||
		slices.ContainsFunc(rechazos(), func(regla rechazo) bool { return errors.Is(err, regla.regla) })
}

func pedidoInvalido(w http.ResponseWriter, r *http.Request) {
	responder(w, r, http.StatusBadRequest, map[string]string{"error": "El pedido no es válido."})
}

func responderError(w http.ResponseWriter, r *http.Request, err error) {
	var rechazado dominio.PagoRechazado
	if errors.As(err, &rechazado) {
		responder(w, r, http.StatusPaymentRequired, map[string]string{"error": rechazado.Motivo, "codigo": "pago-rechazado"})
		return
	}
	var invalido dominio.DatoInvalido
	if errors.As(err, &invalido) && !errors.Is(err, dominio.ErrDocumentoRepetido) {
		responderDatoInvalido(w, r, invalido)
		return
	}
	for _, regla := range rechazos() {
		if errors.Is(err, regla.regla) {
			responder(w, r, regla.estado, map[string]string{"error": regla.mensaje, "codigo": regla.codigo})
			return
		}
	}
	slog.ErrorContext(r.Context(), "falló el apartado de asientos", "ruta", r.Pattern, "error", err)
	responder(w, r, http.StatusInternalServerError, map[string]string{"error": http.StatusText(http.StatusInternalServerError)})
}

// responder no deja que se guarde la respuesta: los asientos cambian a cada momento y la compra es
// de una sola persona.
func responder(w http.ResponseWriter, r *http.Request, estado int, cuerpo any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(estado)
	if err := json.NewEncoder(w).Encode(cuerpo); err != nil {
		slog.ErrorContext(r.Context(), "falló la respuesta", "ruta", r.Pattern, "error", err)
	}
}
