package dominio

// ParadaDelRecorrido es una parada de la salida marcada según el tramo del pasajero.
type ParadaDelRecorrido struct {
	Parada
	Sube bool
	Baja bool
}

// MarcarRecorrido marca, en todas las paradas de la salida, dónde sube y dónde baja el pasajero.
// Falla con ErrViajeNoEncontrado si alguna de las dos no está en la ruta o si no baja después de
// subir.
func MarcarRecorrido(paradas []Parada, sube, baja int) ([]ParadaDelRecorrido, error) {
	if sube >= baja {
		return nil, ErrViajeNoEncontrado
	}
	recorrido := make([]ParadaDelRecorrido, len(paradas))
	encontradas := 0
	for i, parada := range paradas {
		recorrido[i] = ParadaDelRecorrido{Parada: parada, Sube: parada.Orden == sube, Baja: parada.Orden == baja}
		if recorrido[i].Sube || recorrido[i].Baja {
			encontradas++
		}
	}
	if encontradas != 2 {
		return nil, ErrViajeNoEncontrado
	}
	return recorrido, nil
}
