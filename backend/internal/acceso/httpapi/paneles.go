package httpapi

import (
	"net/http"

	"github.com/andr2116d/puriy/backend/internal/acceso/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/acceso/dominio"
)

type panel struct {
	ruta       string
	nombre     string
	permitidos []dominio.Rol
}

var paneles = []panel{
	{ruta: "mis-viajes", nombre: "Mis viajes", permitidos: []dominio.Rol{dominio.Pasajero}},
	{ruta: "venta-terminal", nombre: "Venta en terminal", permitidos: []dominio.Rol{dominio.AgenteVentas}},
	{ruta: "embarque", nombre: "Embarque", permitidos: []dominio.Rol{dominio.AgenteEmbarque}},
	{ruta: "resumen", nombre: "Resumen", permitidos: []dominio.Rol{dominio.Supervisor, dominio.Administracion}},
}

func registrarPaneles(ruteador *http.ServeMux, autorizacion *aplicacion.Autorizacion) {
	for _, p := range paneles {
		ruteador.Handle("GET /api/paneles/"+p.ruta, Exigir(autorizacion, p.permitidos...)(nombreDelPanel(p.nombre)))
	}
}

func nombreDelPanel(nombre string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		responderJSON(w, r, map[string]string{"panel": nombre})
	})
}
