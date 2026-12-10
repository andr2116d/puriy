// Package dominio tiene las reglas para programar rutas, buses y salidas.
package dominio

import (
	"errors"
	"fmt"
)

var (
	ErrSinTarifa      = errors.New("el tramo no tiene tarifa para ese tipo de asiento")
	ErrTarifaInvalida = errors.New("tarifa inválida")
)

// Tramo va de una parada a otra más adelante de la ruta; cada parada se nombra por su orden, desde 1.
type Tramo struct {
	Origen  int
	Destino int
}

// SeCruza dice si los dos tramos comparten algún trecho del viaje. Bajar en una parada donde otro sube
// no es cruzarse, así un asiento se vende dos veces en la misma salida.
func (t Tramo) SeCruza(otro Tramo) bool {
	return t.Origen < otro.Destino && otro.Origen < t.Destino
}

type Tarifa struct {
	Tramo          Tramo
	TipoAsiento    string
	PrecioCentimos int64
}

type claveTarifa struct {
	tramo Tramo
	tipo  string
}

// Tarifario tiene el precio de cada tramo de una salida por tipo de asiento.
type Tarifario struct {
	precios map[claveTarifa]int64
}

func NuevoTarifario(tarifas []Tarifa) (Tarifario, error) {
	precios := make(map[claveTarifa]int64, len(tarifas))
	for _, t := range tarifas {
		if err := revisarTarifa(t); err != nil {
			return Tarifario{}, err
		}
		clave := claveTarifa{tramo: t.Tramo, tipo: t.TipoAsiento}
		if _, repetida := precios[clave]; repetida {
			return Tarifario{}, fmt.Errorf("%w: el tramo %d-%d en %s está dos veces", ErrTarifaInvalida, t.Tramo.Origen, t.Tramo.Destino, t.TipoAsiento)
		}
		precios[clave] = t.PrecioCentimos
	}
	return Tarifario{precios: precios}, nil
}

func revisarTarifa(t Tarifa) error {
	switch {
	case t.Tramo.Origen < 1 || t.Tramo.Destino <= t.Tramo.Origen:
		return fmt.Errorf("%w: el tramo %d-%d no va hacia adelante", ErrTarifaInvalida, t.Tramo.Origen, t.Tramo.Destino)
	case t.TipoAsiento == "":
		return fmt.Errorf("%w: falta el tipo de asiento", ErrTarifaInvalida)
	case t.PrecioCentimos <= 0:
		return fmt.Errorf("%w: el precio debe ser mayor que cero", ErrTarifaInvalida)
	}
	return nil
}

// Precio devuelve lo que cuesta el tramo en ese tipo de asiento. Cada tramo tiene su propia tarifa:
// si no la tiene, falla con ErrSinTarifa en lugar de usar la de un tramo más largo.
func (t Tarifario) Precio(tramo Tramo, tipoAsiento string) (int64, error) {
	precio, ok := t.precios[claveTarifa{tramo: tramo, tipo: tipoAsiento}]
	if !ok {
		return 0, fmt.Errorf("%w: %d-%d en %s", ErrSinTarifa, tramo.Origen, tramo.Destino, tipoAsiento)
	}
	return precio, nil
}
