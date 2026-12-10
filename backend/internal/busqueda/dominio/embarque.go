package dominio

import "time"

// presentacion es cuánto antes de que el bus pase por su parada debe llegar el pasajero a la
// terminal, para embarcar con su equipaje.
const presentacion = 30 * time.Minute

// HoraDePresentarse es la hora a la que el pasajero debe estar en la terminal donde sube.
func HoraDePresentarse(sube Parada) time.Time {
	return sube.Hora.Add(-presentacion)
}
