package httpapi

import (
	"net/http"
	"strconv"
	"time"

	"github.com/andr2116d/puriy/backend/internal/busqueda/dominio"
)

// La ficha cambia poco: un minuto en el navegador ahorra pedidos al volver a la página del viaje, y
// un cambio de terminal se ve al minuto siguiente.
const cacheFicha = "public, max-age=60"

type paradaDelRecorrido struct {
	parada
	Sube bool `json:"sube"`
	Baja bool `json:"baja"`
}

type terminalDeEmbarque struct {
	Nombre     string `json:"nombre"`
	Ciudad     string `json:"ciudad"`
	Direccion  string `json:"direccion"`
	Referencia string `json:"referencia"`
}

type pisoDelBus struct {
	Numero      int    `json:"numero"`
	TipoAsiento string `json:"tipoAsiento"`
	Asientos    int    `json:"asientos"`
}

type versionDeFoto struct {
	Ancho int    `json:"ancho"`
	URL   string `json:"url"`
}

type fotoDelBus struct {
	Versiones []versionDeFoto `json:"versiones"`
}

type fichaDelViaje struct {
	SalidaID    int64                `json:"salidaId"`
	Recorrido   []paradaDelRecorrido `json:"recorrido"`
	Embarque    terminalDeEmbarque   `json:"embarque"`
	Presentarse time.Time            `json:"presentarse"`
	Pisos       []pisoDelBus         `json:"pisos"`
	Fotos       []fotoDelBus         `json:"fotos"`
}

func (m manejador) ficha(w http.ResponseWriter, r *http.Request) {
	salidaID, errSalida := strconv.ParseInt(r.PathValue("salida"), 10, 64)
	sube, errSube := strconv.Atoi(r.URL.Query().Get("sube"))
	baja, errBaja := strconv.Atoi(r.URL.Query().Get("baja"))
	if errSalida != nil || errSube != nil || errBaja != nil {
		responderError(w, r, dominio.ErrViajeNoEncontrado)
		return
	}
	ficha, err := m.Ficha.Ficha(r.Context(), salidaID, sube, baja)
	if err != nil {
		responderError(w, r, err)
		return
	}
	w.Header().Set("Cache-Control", cacheFicha)
	responder(w, r, http.StatusOK, aFicha(ficha))
}

func aFicha(ficha dominio.FichaDelViaje) fichaDelViaje {
	respuesta := fichaDelViaje{
		SalidaID:    ficha.SalidaID,
		Recorrido:   make([]paradaDelRecorrido, len(ficha.Recorrido)),
		Embarque:    terminalDeEmbarque(ficha.Embarque),
		Presentarse: ficha.Presentarse,
		Pisos:       make([]pisoDelBus, len(ficha.Pisos)),
		Fotos:       make([]fotoDelBus, len(ficha.Fotos)),
	}
	for i, p := range ficha.Recorrido {
		respuesta.Recorrido[i] = paradaDelRecorrido{parada: parada(p.Parada), Sube: p.Sube, Baja: p.Baja}
	}
	for i, p := range ficha.Pisos {
		respuesta.Pisos[i] = pisoDelBus(p)
	}
	for i, f := range ficha.Fotos {
		respuesta.Fotos[i].Versiones = make([]versionDeFoto, len(f.Versiones))
		for j, v := range f.Versiones {
			respuesta.Fotos[i].Versiones[j] = versionDeFoto{Ancho: v.Ancho, URL: v.URL}
		}
	}
	return respuesta
}
