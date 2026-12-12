package httpapi

import (
	"net/http"
	"strconv"

	"github.com/andr2116d/puriy/backend/internal/busqueda/dominio"
)

type servicioDelViaje struct {
	TipoAsiento    string `json:"tipoAsiento"`
	Pisos          []int  `json:"pisos"`
	PrecioCentimos int64  `json:"precioCentimos"`
	AsientosLibres int    `json:"asientosLibres"`
	Agotado        bool   `json:"agotado"`
}

type detalleViaje struct {
	SalidaID        int64              `json:"salidaId"`
	Sube            parada             `json:"sube"`
	Baja            parada             `json:"baja"`
	DuracionMinutos int                `json:"duracionMinutos"`
	Comodidades     []string           `json:"comodidades"`
	Servicios       []servicioDelViaje `json:"servicios"`
}

// servicios nunca se guarda en CloudFront ni en el navegador: el precio que se elige es el vigente.
func (m manejador) servicios(w http.ResponseWriter, r *http.Request) {
	salidaID, errSalida := strconv.ParseInt(r.PathValue("salida"), 10, 64)
	sube, errSube := strconv.Atoi(r.URL.Query().Get("sube"))
	baja, errBaja := strconv.Atoi(r.URL.Query().Get("baja"))
	if errSalida != nil || errSube != nil || errBaja != nil {
		responderError(w, r, dominio.ErrViajeNoEncontrado)
		return
	}
	detalle, err := m.Eleccion.Servicios(r.Context(), salidaID, sube, baja)
	if err != nil {
		responderError(w, r, err)
		return
	}
	respuesta := detalleViaje{
		SalidaID:        detalle.SalidaID,
		Sube:            parada(detalle.Sube),
		Baja:            parada(detalle.Baja),
		DuracionMinutos: int(detalle.Baja.Hora.Sub(detalle.Sube.Hora).Minutes()),
		Comodidades:     append([]string{}, detalle.Comodidades...),
		Servicios:       make([]servicioDelViaje, len(detalle.Servicios)),
	}
	for i, s := range detalle.Servicios {
		respuesta.Servicios[i] = servicioDelViaje{
			TipoAsiento:    s.TipoAsiento,
			Pisos:          s.Pisos,
			PrecioCentimos: s.PrecioCentimos,
			AsientosLibres: s.AsientosLibres,
			Agotado:        s.Agotado(),
		}
	}
	w.Header().Set("Cache-Control", "no-store")
	responder(w, r, http.StatusOK, respuesta)
}
