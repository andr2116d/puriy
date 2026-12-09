package dominio

import (
	"errors"
	"fmt"
	"time"
)

// DiasHaciaAdelante es hasta dónde se pueden programar salidas desde hoy.
const DiasHaciaAdelante = 90

var (
	ErrFueraDeLosNoventaDias = errors.New("las salidas se programan de 1 a 90 días hacia adelante")
	ErrSalidaPasada          = errors.New("la salida ya pasó")
)

// SalidasDiarias devuelve la primera salida y sus repeticiones a la misma hora cada día. Todas deben
// quedar dentro de los 90 días que siguen a ahora.
func SalidasDiarias(primera time.Time, dias int, ahora time.Time) ([]time.Time, error) {
	if !primera.After(ahora) {
		return nil, fmt.Errorf("%w: %s", ErrSalidaPasada, primera.Format(time.RFC3339))
	}
	limite := ahora.AddDate(0, 0, DiasHaciaAdelante)
	if dias < 1 || primera.AddDate(0, 0, dias-1).After(limite) {
		return nil, fmt.Errorf("%w: %d días desde %s", ErrFueraDeLosNoventaDias, dias, primera.Format(time.DateOnly))
	}
	salidas := make([]time.Time, dias)
	for i := range salidas {
		salidas[i] = primera.AddDate(0, 0, i)
	}
	return salidas, nil
}
