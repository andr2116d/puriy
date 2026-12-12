// Package dominio reúne las reglas de los datos de una persona que se piden igual al comprar y al
// crear una cuenta.
package dominio

import (
	"net/mail"
	"regexp"
)

var (
	formatoCelular   = regexp.MustCompile(`^9[0-9]{8}$`)
	formatoDNI       = regexp.MustCompile(`^[0-9]{8}$`)
	formatoCarne     = regexp.MustCompile(`^[A-Z0-9]{9,12}$`)
	formatoPasaporte = regexp.MustCompile(`^[A-Z0-9]{6,12}$`)
)

// DocumentoValido dice si el número cumple el formato de su tipo: DNI, CE (carné de extranjería) o
// PAS (pasaporte). Las letras deben llegar en mayúsculas.
func DocumentoValido(tipo, numero string) bool {
	switch tipo {
	case "DNI":
		return formatoDNI.MatchString(numero)
	case "CE":
		return formatoCarne.MatchString(numero)
	case "PAS":
		return formatoPasaporte.MatchString(numero)
	}
	return false
}

// CelularValido dice si es un celular peruano: 9 dígitos que empiezan con 9.
func CelularValido(celular string) bool {
	return formatoCelular.MatchString(celular)
}

// CorreoValido acepta solo la dirección, sin nombre ni signos alrededor.
func CorreoValido(correo string) bool {
	direccion, err := mail.ParseAddress(correo)
	return err == nil && direccion.Address == correo
}
