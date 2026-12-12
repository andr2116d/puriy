package dominio

// RutaFrecuente es el trayecto que una cuenta más repite, en ese sentido, y cuántas veces lo hizo.
type RutaFrecuente struct {
	Origen  string
	Destino string
	Veces   int
}

// ResumenDeViajes junta lo que una cuenta compró en un período. Un viaje anulado no cuenta, porque ni
// se viajó ni se gastó, y uno con el pago en revisión tampoco, porque no se sabe si se cobró. Sin
// viajes, todo queda en cero.
type ResumenDeViajes struct {
	Viajes        int
	TotalCentimos int64
	RutaFrecuente RutaFrecuente
	TipoMasUsado  string
}

// ResumirViajes calcula el resumen de los viajes dados. En un empate gana el primer tipo de
// asiento por orden alfabético, y entre rutas la que va primero por origen y luego por destino, para
// que el resultado no dependa del orden.
func ResumirViajes(viajes []Viaje) ResumenDeViajes {
	var resumen ResumenDeViajes
	rutas := map[[2]string]int{}
	tipos := map[string]int{}
	for _, viaje := range viajes {
		if viaje.Estado == ViajeAnulado || viaje.Estado == ViajeEnRevision {
			continue
		}
		resumen.Viajes++
		resumen.TotalCentimos += viaje.TotalCentimos
		rutas[[2]string{viaje.Origen, viaje.Destino}]++
		for _, asiento := range viaje.Asientos {
			if asiento.Tipo != "" {
				tipos[asiento.Tipo]++
			}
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
	var vecesDelTipo int
	for tipo, veces := range tipos {
		if veces > vecesDelTipo || veces == vecesDelTipo && tipo < resumen.TipoMasUsado {
			resumen.TipoMasUsado = tipo
			vecesDelTipo = veces
		}
	}
	return resumen
}
