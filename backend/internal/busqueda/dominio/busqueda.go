// Package dominio tiene las reglas para buscar viajes entre dos ciudades.
package dominio

import (
	"errors"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	peru "github.com/andr2116d/puriy/backend/internal/peru/dominio"
)

// DiasHaciaAdelante es hasta dónde se puede buscar desde hoy.
const DiasHaciaAdelante = 90

// largoMaximoCiudad deja holgura sobre el nombre de ciudad más largo del Perú y evita que un texto
// cualquiera llegue a la base o a la llave de la caché.
const largoMaximoCiudad = 60

var (
	ErrFaltaCiudad    = errors.New("falta el origen o el destino")
	ErrCiudadInvalida = errors.New("la ciudad es más larga que cualquier nombre de ciudad")
	ErrMismaCiudad    = errors.New("el origen y el destino son la misma ciudad")
	ErrFechaInvalida  = errors.New("la fecha no tiene la forma AAAA-MM-DD")
	ErrFechaPasada    = errors.New("la fecha ya pasó")
	ErrFechaLejana    = errors.New("la fecha pasa de los días que se pueden buscar")
)

// ZonaLima es la hora de todo el Perú, que no cambia en el año. Los días de la búsqueda se cuentan
// en esta hora, sin importar dónde esté quien busca.
func ZonaLima() *time.Location {
	return peru.Lima()
}

// Busqueda es un pedido válido de viajes de una ciudad a otra en un día.
type Busqueda struct {
	Origen  string
	Destino string
	fecha   time.Time
}

// NuevaBusqueda acepta una fecha desde hoy hasta 90 días después, contada en la hora de Lima.
func NuevaBusqueda(origen, destino, fecha string, ahora time.Time) (Busqueda, error) {
	origen, destino = strings.TrimSpace(origen), strings.TrimSpace(destino)
	if origen == "" || destino == "" {
		return Busqueda{}, ErrFaltaCiudad
	}
	if utf8.RuneCountInString(origen) > largoMaximoCiudad || utf8.RuneCountInString(destino) > largoMaximoCiudad {
		return Busqueda{}, ErrCiudadInvalida
	}
	if strings.EqualFold(origen, destino) {
		return Busqueda{}, fmt.Errorf("%w: %s", ErrMismaCiudad, origen)
	}
	dia, err := time.ParseInLocation(time.DateOnly, fecha, ZonaLima())
	if err != nil {
		return Busqueda{}, fmt.Errorf("%w: %q", ErrFechaInvalida, fecha)
	}
	ahora = ahora.In(ZonaLima())
	hoy := time.Date(ahora.Year(), ahora.Month(), ahora.Day(), 0, 0, 0, 0, ZonaLima())
	switch {
	case dia.Before(hoy):
		return Busqueda{}, fmt.Errorf("%w: %s", ErrFechaPasada, fecha)
	case dia.After(hoy.AddDate(0, 0, DiasHaciaAdelante)):
		return Busqueda{}, fmt.Errorf("%w: %s", ErrFechaLejana, fecha)
	}
	return Busqueda{Origen: origen, Destino: destino, fecha: dia}, nil
}

// Dia es el día buscado, de la medianoche de Lima a la siguiente.
func (b Busqueda) Dia() (desde, hasta time.Time) {
	return b.fecha, b.fecha.AddDate(0, 0, 1)
}
