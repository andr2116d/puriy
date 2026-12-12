package httpapi

import (
	"context"
	"net/http"
	"strconv"
	"time"

	accesohttp "github.com/andr2116d/puriy/backend/internal/acceso/httpapi"
	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

type Viajes interface {
	Listar(ctx context.Context, usuarioID string, cuales dominio.CualesViajes, pagina int) (dominio.PaginaDeViajes, error)
	Ver(ctx context.Context, usuarioID, codigo string) (dominio.Viaje, error)
}

type asientoDeViaje struct {
	Numero int    `json:"numero"`
	Piso   int    `json:"piso"`
	Tipo   string `json:"tipo"`
}

type viajeDeCuenta struct {
	Codigo        string                `json:"codigo"`
	Origen        string                `json:"origen"`
	Destino       string                `json:"destino"`
	SaleEn        time.Time             `json:"saleEn"`
	Terminal      string                `json:"terminal"`
	Asientos      []asientoDeViaje      `json:"asientos"`
	TotalCentimos int64                 `json:"totalCentimos"`
	Estado        dominio.EstadoDeViaje `json:"estado"`
	Documentos    documentos            `json:"documentos"`
}

func viajeDe(v dominio.Viaje) viajeDeCuenta {
	asientos := make([]asientoDeViaje, len(v.Asientos))
	for i, a := range v.Asientos {
		asientos[i] = asientoDeViaje(a)
	}
	return viajeDeCuenta{
		Codigo: v.Codigo, Origen: v.Origen, Destino: v.Destino, SaleEn: v.SaleEn, Terminal: v.Terminal, Asientos: asientos,
		TotalCentimos: v.TotalCentimos, Estado: v.Estado, Documentos: documentosDe(v.Documentos),
	}
}

// misViajes lista las ventas de quien tiene sesión. La cuenta sale del token verificado: nadie ve
// los viajes de otra cuenta cambiando algo en la dirección.
func (m manejador) misViajes(w http.ResponseWriter, r *http.Request) {
	quien, ok := accesohttp.IdentidadDe(r.Context())
	consulta := r.URL.Query()
	cuales := dominio.ViajesProximos
	if tipo := consulta.Get("tipo"); tipo != "" {
		cuales = dominio.CualesViajes(tipo)
	}
	pagina := 1
	var errPagina error
	if texto := consulta.Get("pagina"); texto != "" {
		pagina, errPagina = strconv.Atoi(texto)
	}
	if !ok || errPagina != nil {
		pedidoInvalido(w, r)
		return
	}
	encontrada, err := m.viajes.Listar(r.Context(), quien.UsuarioID, cuales, pagina)
	if err != nil {
		responderError(w, r, err)
		return
	}
	viajes := make([]viajeDeCuenta, len(encontrada.Viajes))
	for i, v := range encontrada.Viajes {
		viajes[i] = viajeDe(v)
	}
	responder(w, r, http.StatusOK, map[string]any{"viajes": viajes, "hayMas": encontrada.HayMas})
}

// unViaje lee un boleto de la cuenta. Uno de otra cuenta responde 404 igual que uno que no existe.
func (m manejador) unViaje(w http.ResponseWriter, r *http.Request) {
	quien, ok := accesohttp.IdentidadDe(r.Context())
	if !ok {
		pedidoInvalido(w, r)
		return
	}
	viaje, err := m.viajes.Ver(r.Context(), quien.UsuarioID, r.PathValue("codigo"))
	if err != nil {
		responderError(w, r, err)
		return
	}
	responder(w, r, http.StatusOK, viajeDe(viaje))
}
