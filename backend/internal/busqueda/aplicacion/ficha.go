package aplicacion

import (
	"context"
	"fmt"

	"github.com/andr2116d/puriy/backend/internal/busqueda/dominio"
)

// Fichas lee de la base lo que describe una salida: por dónde pasa, dónde para y cómo es su bus.
type Fichas interface {
	Recorrido(ctx context.Context, salidaID int64) ([]dominio.Parada, error)
	TerminalDeEmbarque(ctx context.Context, salidaID int64, sube int) (dominio.TerminalDeEmbarque, error)
	PisosDelBus(ctx context.Context, salidaID int64) ([]dominio.PisoDelBus, error)
	FotosDelBus(ctx context.Context, salidaID int64) ([]string, error)
}

// Ficha arma la ficha de un viaje para que el pasajero sepa cómo va a viajar antes de elegir sus
// asientos.
type Ficha struct {
	fichas      Fichas
	origenFotos string
}

// NuevaFicha recibe el origen que sirve las fotos, como la distribución de CloudFront de medios.
func NuevaFicha(fichas Fichas, origenFotos string) *Ficha {
	return &Ficha{fichas: fichas, origenFotos: origenFotos}
}

// Ficha devuelve la ficha del viaje en el tramo de la parada sube a la parada baja. Si la salida no
// existe, está cancelada o no pasa por esas paradas, devuelve dominio.ErrViajeNoEncontrado.
func (f *Ficha) Ficha(ctx context.Context, salidaID int64, sube, baja int) (dominio.FichaDelViaje, error) {
	paradas, err := f.fichas.Recorrido(ctx, salidaID)
	if err != nil {
		return dominio.FichaDelViaje{}, fmt.Errorf("leer el recorrido de la salida %d: %w", salidaID, err)
	}
	recorrido, err := dominio.MarcarRecorrido(paradas, sube, baja)
	if err != nil {
		return dominio.FichaDelViaje{}, fmt.Errorf("salida %d de la parada %d a la %d: %w", salidaID, sube, baja, err)
	}
	embarque, err := f.fichas.TerminalDeEmbarque(ctx, salidaID, sube)
	if err != nil {
		return dominio.FichaDelViaje{}, fmt.Errorf("leer la terminal de embarque de la salida %d: %w", salidaID, err)
	}
	pisos, err := f.fichas.PisosDelBus(ctx, salidaID)
	if err != nil {
		return dominio.FichaDelViaje{}, fmt.Errorf("leer los pisos del bus de la salida %d: %w", salidaID, err)
	}
	claves, err := f.fichas.FotosDelBus(ctx, salidaID)
	if err != nil {
		return dominio.FichaDelViaje{}, fmt.Errorf("leer las fotos del bus de la salida %d: %w", salidaID, err)
	}
	return dominio.FichaDelViaje{
		SalidaID:    salidaID,
		Pisos:       pisos,
		Fotos:       f.fotos(claves),
		Recorrido:   recorrido,
		Embarque:    embarque,
		Presentarse: dominio.HoraDePresentarse(paradaDondeSube(recorrido)),
	}, nil
}

func paradaDondeSube(recorrido []dominio.ParadaDelRecorrido) dominio.Parada {
	for _, parada := range recorrido {
		if parada.Sube {
			return parada.Parada
		}
	}
	return dominio.Parada{}
}

// fotos deja afuera una clave que no es de una original: sin versiones publicadas no hay qué mostrar,
// y una foto rota no debe impedir ver el resto de la ficha.
func (f *Ficha) fotos(claves []string) []dominio.FotoDelBus {
	fotos := []dominio.FotoDelBus{}
	for _, clave := range claves {
		foto, err := dominio.FotoPublicada(clave)
		if err != nil {
			continue
		}
		fotos = append(fotos, foto.Desde(f.origenFotos))
	}
	return fotos
}
