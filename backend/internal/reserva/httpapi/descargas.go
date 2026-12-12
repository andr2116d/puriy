package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	accesohttp "github.com/andr2116d/puriy/backend/internal/acceso/httpapi"
	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

type Descargas interface {
	DeCuenta(ctx context.Context, usuarioID, codigo string, descarga dominio.Descarga) (string, error)
	DeCompra(ctx context.Context, conexion string, consulta dominio.Consulta, descarga dominio.Descarga) (string, error)
}

// archivos traduce lo que pide la web. Uno desconocido queda en cero y el caso de uso lo rechaza
// como un archivo que no existe.
var archivos = map[string]dominio.Archivo{"boleto": dominio.ArchivoBoleto, "comprobante": dominio.ArchivoComprobante}

type enlace struct {
	Enlace string `json:"enlace"`
}

// descargarDeCuenta entrega el enlace de un archivo de una venta de la cuenta. La cuenta sale del
// token: cambiar el código en la dirección por el de otra venta responde 404.
func (m manejador) descargarDeCuenta(w http.ResponseWriter, r *http.Request) {
	quien, ok := accesohttp.IdentidadDe(r.Context())
	consulta := r.URL.Query()
	descarga := dominio.Descarga{Archivo: archivos[consulta.Get("archivo")]}
	var errAsiento error
	if texto := consulta.Get("asiento"); texto != "" {
		descarga.Asiento, errAsiento = strconv.Atoi(texto)
	}
	if !ok || errAsiento != nil {
		pedidoInvalido(w, r)
		return
	}
	firmado, err := m.descargas.DeCuenta(r.Context(), quien.UsuarioID, r.PathValue("codigo"), descarga)
	if err != nil {
		responderError(w, r, err)
		return
	}
	responder(w, r, http.StatusOK, enlace{Enlace: firmado})
}

type descargaSinCuenta struct {
	Codigo          string `json:"codigo"`
	TipoDocumento   string `json:"tipoDocumento"`
	NumeroDocumento string `json:"numeroDocumento"`
	Archivo         string `json:"archivo"`
	Asiento         int    `json:"asiento"`
}

// descargarSinCuenta recibe el código y el documento en el cuerpo, como la búsqueda de «Mis
// compras», para que no queden en el historial ni en los registros de CloudFront.
func (m manejador) descargarSinCuenta(w http.ResponseWriter, r *http.Request) {
	var cuerpo descargaSinCuenta
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maximoCuerpo)).Decode(&cuerpo); err != nil {
		pedidoInvalido(w, r)
		return
	}
	consulta := dominio.Consulta{Codigo: cuerpo.Codigo, TipoDocumento: cuerpo.TipoDocumento, NumeroDocumento: cuerpo.NumeroDocumento}
	descarga := dominio.Descarga{Archivo: archivos[cuerpo.Archivo], Asiento: cuerpo.Asiento}
	firmado, err := m.descargas.DeCompra(r.Context(), accesohttp.Conexion(r, m.proxies), consulta, descarga)
	if err != nil {
		responderError(w, r, err)
		return
	}
	responder(w, r, http.StatusOK, enlace{Enlace: firmado})
}
