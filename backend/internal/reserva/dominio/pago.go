package dominio

import (
	"crypto/rand"
	"regexp"
)

// Sin 0, O, 1 ni I, que se confunden al dictar el código.
const alfabetoDeCodigo = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"

// NuevoCodigo devuelve un código de reserva de 6 caracteres.
func NuevoCodigo() string {
	// El alfabeto tiene 32 caracteres, así cada byte cae en uno sin favorecer a ninguno.
	codigo := make([]byte, 6)
	_, _ = rand.Read(codigo)
	for i := range codigo {
		codigo[i] = alfabetoDeCodigo[int(codigo[i])%len(alfabetoDeCodigo)]
	}
	return string(codigo)
}

// Un número de tarjeta tiene de 13 a 19 dígitos, a veces separados por espacios o guiones.
var numeroDeTarjeta = regexp.MustCompile(`(?:[0-9][ -]?){12,18}[0-9]`)

// PareceTarjeta dice si el texto trae algo con forma de número de tarjeta, que nunca debe llegar a
// Puriy.
func PareceTarjeta(texto string) bool {
	return numeroDeTarjeta.MatchString(texto)
}
