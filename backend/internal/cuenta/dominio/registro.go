// Package dominio define las reglas para crear y confirmar la cuenta de un pasajero.
package dominio

import (
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"

	persona "github.com/andr2116d/puriy/backend/internal/persona/dominio"
)

// VersionTerminos es la versión de los términos y la política de privacidad que se aceptan hoy. Si
// cambia, quien se registra debe aceptar la nueva.
const VersionTerminos = "2026-12"

const (
	maximoNombre     = 50
	minimoContrasena = 8
	maximoContrasena = 64
)

var (
	ErrNombreInvalido      = errors.New("nombre inválido")
	ErrDocumentoInvalido   = errors.New("documento inválido")
	ErrCelularInvalido     = errors.New("celular inválido")
	ErrCorreoInvalido      = errors.New("correo inválido")
	ErrContrasenaDebil     = errors.New("contraseña débil")
	ErrTerminosSinAceptar  = errors.New("términos sin aceptar")
	ErrDocumentoRegistrado = errors.New("ya existe una cuenta con este documento")
	ErrCorreoRegistrado    = errors.New("ya existe una cuenta con este correo")
)

// Registro son los datos que una persona escribe para crear su cuenta. Terminos es la versión que
// aceptó; vacía si no los aceptó.
type Registro struct {
	Nombres         string
	Apellidos       string
	TipoDocumento   string
	NumeroDocumento string
	Celular         string
	Correo          string
	Contrasena      string
	Terminos        string
}

// DatosInvalidos dice, por cada campo que no cumple, qué regla falló. Nunca lleva lo escrito, así no
// termina en un log.
type DatosInvalidos map[string]error

func (d DatosInvalidos) Error() string {
	campos := make([]string, 0, len(d))
	for campo, regla := range d {
		campos = append(campos, campo+": "+regla.Error())
	}
	return "datos inválidos: " + strings.Join(campos, ", ")
}

// Normalizar quita los espacios de los bordes, pone el documento en mayúsculas y el correo en
// minúsculas. La contraseña queda tal cual.
func (r Registro) Normalizar() Registro {
	r.Nombres = strings.TrimSpace(r.Nombres)
	r.Apellidos = strings.TrimSpace(r.Apellidos)
	r.TipoDocumento = strings.TrimSpace(r.TipoDocumento)
	r.NumeroDocumento = strings.ToUpper(strings.TrimSpace(r.NumeroDocumento))
	r.Celular = strings.TrimSpace(r.Celular)
	r.Correo = strings.ToLower(strings.TrimSpace(r.Correo))
	return r
}

// Revisar devuelve DatosInvalidos con todos los campos que no cumplen, para explicarlos juntos.
func (r Registro) Revisar() error {
	invalidos := DatosInvalidos{}
	if !nombreValido(r.Nombres) {
		invalidos["nombres"] = ErrNombreInvalido
	}
	if !nombreValido(r.Apellidos) {
		invalidos["apellidos"] = ErrNombreInvalido
	}
	if !persona.DocumentoValido(r.TipoDocumento, r.NumeroDocumento) {
		invalidos["numeroDocumento"] = ErrDocumentoInvalido
	}
	if !persona.CelularValido(r.Celular) {
		invalidos["celular"] = ErrCelularInvalido
	}
	if !persona.CorreoValido(r.Correo) {
		invalidos["correo"] = ErrCorreoInvalido
	}
	if !contrasenaValida(r.Contrasena) {
		invalidos["contrasena"] = ErrContrasenaDebil
	}
	if r.Terminos != VersionTerminos {
		invalidos["terminos"] = ErrTerminosSinAceptar
	}
	if len(invalidos) > 0 {
		return invalidos
	}
	return nil
}

// Documento junta el tipo y el número, que es lo que identifica a la persona.
func (r Registro) Documento() string {
	return r.TipoDocumento + " " + r.NumeroDocumento
}

func nombreValido(nombre string) bool {
	return strings.TrimSpace(nombre) != "" && utf8.RuneCountInString(nombre) <= maximoNombre
}

func contrasenaValida(contrasena string) bool {
	largo := utf8.RuneCountInString(contrasena)
	if largo < minimoContrasena || largo > maximoContrasena {
		return false
	}
	return strings.IndexFunc(contrasena, unicode.IsLetter) >= 0 && strings.IndexFunc(contrasena, unicode.IsDigit) >= 0
}
