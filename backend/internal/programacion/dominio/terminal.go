package dominio

import (
	"errors"
	"fmt"
	"strings"
)

// ErrOtraCiudad indica que la terminal nueva no está en la ciudad de la parada. Las ciudades y su
// orden los fija la ruta, con sus tarifas por tramo; una salida solo puede cambiar de terminal
// dentro de la misma ciudad.
var ErrOtraCiudad = errors.New("la terminal está en otra ciudad")

// Terminal es donde el bus para. La dirección y la referencia son para que el pasajero llegue a
// embarcar; pueden estar vacías en las terminales registradas antes de pedirlas.
type Terminal struct {
	ID         int64
	Nombre     string
	Ciudad     string
	Direccion  string
	Referencia string
}

func RevisarCambioDeTerminal(actual, nueva Terminal) error {
	if !strings.EqualFold(actual.Ciudad, nueva.Ciudad) {
		return fmt.Errorf("%w: %s está en %s y la parada en %s", ErrOtraCiudad, nueva.Nombre, nueva.Ciudad, actual.Ciudad)
	}
	return nil
}
