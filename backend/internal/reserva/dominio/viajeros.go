package dominio

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	persona "github.com/andr2116d/puriy/backend/internal/persona/dominio"
)

const maximoNombre = 50

var (
	ErrFaltanPasajeros    = errors.New("cada asiento necesita su pasajero")
	ErrDocumentoInvalido  = errors.New("documento inválido")
	ErrDocumentoRepetido  = errors.New("la persona ya tiene un asiento en el viaje")
	ErrNombreInvalido     = errors.New("nombre inválido")
	ErrNacimientoInvalido = errors.New("fecha de nacimiento inválida")
	ErrCorreoInvalido     = errors.New("correo inválido")
	ErrCelularInvalido    = errors.New("celular inválido")
	ErrRUCInvalido        = errors.New("RUC inválido")
)

var formatoRUC = regexp.MustCompile(`^[0-9]{11}$`)

type Pasajero struct {
	Asiento         int
	TipoDocumento   string
	NumeroDocumento string
	Nombres         string
	Apellidos       string
	Nacimiento      time.Time
}

// Contacto es de quien compra, que puede no viajar. Su documento le deja encontrar la compra sin
// cuenta y, al crear una, que sus compras pasen a ella.
type Contacto struct {
	Correo          string
	Celular         string
	TipoDocumento   string
	NumeroDocumento string
}

// Viajeros son los datos que se piden antes de pagar. Sin RUC el comprobante es una boleta.
type Viajeros struct {
	Pasajeros []Pasajero
	Contacto  Contacto
	RUC       string
}

// DatoInvalido dice qué campo no cumple su regla. Nunca lleva el valor escrito, así no termina en
// un log.
type DatoInvalido struct {
	Campo string
	Regla error
}

func (d DatoInvalido) Error() string { return d.Campo + ": " + d.Regla.Error() }

func (d DatoInvalido) Unwrap() error { return d.Regla }

// Revisar comprueba que haya un pasajero por cada asiento de la compra y que cada dato cumpla su
// regla.
func (v Viajeros) Revisar(asientos []int, ahora time.Time) error {
	pedidos := make([]int, len(v.Pasajeros))
	for i, p := range v.Pasajeros {
		pedidos[i] = p.Asiento
	}
	slices.Sort(pedidos)
	esperados := slices.Sorted(slices.Values(asientos))
	if len(esperados) == 0 || !slices.Equal(pedidos, esperados) {
		return DatoInvalido{Campo: "pasajeros", Regla: ErrFaltanPasajeros}
	}
	vistos := make(map[string]bool, len(v.Pasajeros))
	for i, p := range v.Pasajeros {
		campo := func(nombre string, regla error) error {
			return DatoInvalido{Campo: fmt.Sprintf("pasajeros.%d.%s", i, nombre), Regla: regla}
		}
		documento := p.TipoDocumento + " " + p.NumeroDocumento
		switch {
		case !persona.DocumentoValido(p.TipoDocumento, p.NumeroDocumento):
			return campo("numeroDocumento", ErrDocumentoInvalido)
		case vistos[documento]:
			return campo("numeroDocumento", ErrDocumentoRepetido)
		case !nombreValido(p.Nombres):
			return campo("nombres", ErrNombreInvalido)
		case !nombreValido(p.Apellidos):
			return campo("apellidos", ErrNombreInvalido)
		case p.Nacimiento.Year() < 1900 || p.Nacimiento.After(ahora):
			return campo("fechaNacimiento", ErrNacimientoInvalido)
		}
		vistos[documento] = true
	}
	return v.revisarCompra()
}

func (v Viajeros) revisarCompra() error {
	switch {
	case !persona.CorreoValido(v.Contacto.Correo):
		return DatoInvalido{Campo: "contacto.correo", Regla: ErrCorreoInvalido}
	case !persona.CelularValido(v.Contacto.Celular):
		return DatoInvalido{Campo: "contacto.celular", Regla: ErrCelularInvalido}
	case !persona.DocumentoValido(v.Contacto.TipoDocumento, v.Contacto.NumeroDocumento):
		return DatoInvalido{Campo: "contacto.numeroDocumento", Regla: ErrDocumentoInvalido}
	case v.RUC != "" && !formatoRUC.MatchString(v.RUC):
		return DatoInvalido{Campo: "ruc", Regla: ErrRUCInvalido}
	}
	return nil
}

func nombreValido(nombre string) bool {
	return strings.TrimSpace(nombre) != "" && utf8.RuneCountInString(nombre) <= maximoNombre
}
