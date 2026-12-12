package dominio

// RutaFrecuente es el trayecto que una cuenta más repite, en ese sentido, y cuántas veces lo hizo.
type RutaFrecuente struct {
	Origen  string
	Destino string
	Veces   int
}

// ResumenDeViajes junta lo que una cuenta hizo en un período. Un viaje anulado no cuenta: ni se viajó
// ni se gastó. Sin viajes, todo queda en cero.
type ResumenDeViajes struct {
	Viajes          int
	TotalCentimos   int64
	RutaFrecuente   RutaFrecuente
	AsientoMasUsado int
}

// ResumirViajes calcula el resumen de los viajes dados. En un empate gana el asiento menor, y entre
// rutas la que va primero por origen y luego por destino, para que el resultado no dependa del orden.
func ResumirViajes(viajes []Viaje) ResumenDeViajes {
	var resumen ResumenDeViajes
	rutas := map[[2]string]int{}
	asientos := map[int]int{}
	for _, viaje := range viajes {
		if viaje.Estado == ViajeAnulado {
			continue
		}
		resumen.Viajes++
		resumen.TotalCentimos += viaje.TotalCentimos
		rutas[[2]string{viaje.Origen, viaje.Destino}]++
		for _, asiento := range viaje.Asientos {
			asientos[asiento.Numero]++
		}
	}
	for ruta, veces := range rutas {
		mejor := resumen.RutaFrecuente
		gana := veces > mejor.Veces ||
			veces == mejor.Veces && (ruta[0] < mejor.Origen || ruta[0] == mejor.Origen && ruta[1] < mejor.Destino)
		if gana {
			resumen.RutaFrecuente = RutaFrecuente{Origen: ruta[0], Destino: ruta[1], Veces: veces}
		}
	}
	var vecesDelAsiento int
	for asiento, veces := range asientos {
		if veces > vecesDelAsiento || veces == vecesDelAsiento && asiento < resumen.AsientoMasUsado {
			resumen.AsientoMasUsado = asiento
			vecesDelAsiento = veces
		}
	}
	return resumen
}
