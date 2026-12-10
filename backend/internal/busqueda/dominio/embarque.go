package dominio

import "time"

// presentacion es cuánto antes de que el bus pase por su parada debe llegar el pasajero a la
// terminal, para embarcar con su equipaje.
const presentacion = 30 * time.Minute

// HoraDePresentarse es la hora a la que el pasajero debe estar en la terminal donde sube.
func HoraDePresentarse(sube Parada) time.Time {
	return sube.Hora.Add(-presentacion)
}

// TerminalDeEmbarque es la terminal donde sube el pasajero, con lo que necesita para llegar. La
// dirección y la referencia pueden estar vacías en terminales registradas antes de pedirlas.
type TerminalDeEmbarque struct {
	Nombre     string
	Ciudad     string
	Direccion  string
	Referencia string
}

// FichaDelViaje es lo que el pasajero revisa antes de elegir sus asientos: por dónde pasa el bus,
// dónde y a qué hora se presenta, cómo es el bus y sus fotos.
type FichaDelViaje struct {
	SalidaID    int64
	Recorrido   []ParadaDelRecorrido
	Embarque    TerminalDeEmbarque
	Presentarse time.Time
	Pisos       []PisoDelBus
	Fotos       []FotoDelBus
}
