package dominio

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"regexp"
	"time"
)

const (
	// VigenciaCodigo es cuánto vale el código que confirma el correo.
	VigenciaCodigo = 15 * time.Minute
	// MaximoIntentosCodigo frena a quien prueba códigos al azar: después hay que pedir otro.
	MaximoIntentosCodigo = 5
	// MaximoRegistrosPorHora son los intentos de crear una cuenta o pedir un código desde una misma
	// conexión en una hora.
	MaximoRegistrosPorHora = 10
	// VentanaRegistros es la hora en la que se cuentan esos intentos.
	VentanaRegistros = time.Hour
)

var (
	ErrCodigoInvalido     = errors.New("el código no coincide")
	ErrCodigoVencido      = errors.New("el código venció o no existe")
	ErrDemasiadosIntentos = errors.New("demasiados intentos")
)

var formatoCodigo = regexp.MustCompile(`^[0-9]{6}$`)

// NuevoCodigo arma un código de 6 dígitos con el azar que recibe, que debe ser crypto/rand. El sesgo
// de reducir 32 bits a un millón de valores es menor a una parte en cuatro mil.
func NuevoCodigo(azar io.Reader) (string, error) {
	var bytes [4]byte
	if _, err := io.ReadFull(azar, bytes[:]); err != nil {
		return "", fmt.Errorf("leer el azar del código: %w", err)
	}
	return fmt.Sprintf("%06d", binary.BigEndian.Uint32(bytes[:])%1_000_000), nil
}

// CodigoBienEscrito dice si tiene la forma de un código, antes de buscarlo.
func CodigoBienEscrito(codigo string) bool {
	return formatoCodigo.MatchString(codigo)
}
