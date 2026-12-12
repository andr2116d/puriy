package dominio

import (
	"errors"
	"strings"

	persona "github.com/andr2116d/puriy/backend/internal/persona/dominio"
)

// ErrCuentaIncompleta es un evento que nunca podrá atenderse, por eso termina en la cola de errores.
var ErrCuentaIncompleta = errors.New("la cuenta confirmada no trae su usuario, su correo o un documento válido")

// CuentaConfirmada es la cuenta nueva de un pasajero, con el correo y el documento con que puede
// haber comprado antes sin cuenta.
type CuentaConfirmada struct {
	UsuarioID       string
	Correo          string
	TipoDocumento   string
	NumeroDocumento string
}

// Normalizada escribe el correo y el documento como al comprar, así dan las mismas huellas.
func (c CuentaConfirmada) Normalizada() CuentaConfirmada {
	return CuentaConfirmada{
		UsuarioID:       strings.TrimSpace(c.UsuarioID),
		Correo:          NormalizarCorreo(c.Correo),
		TipoDocumento:   NormalizarDocumento(c.TipoDocumento),
		NumeroDocumento: NormalizarDocumento(c.NumeroDocumento),
	}
}

func (c CuentaConfirmada) Completa() bool {
	return c.UsuarioID != "" && c.Correo != "" && persona.DocumentoValido(c.TipoDocumento, c.NumeroDocumento)
}

// NormalizarCorreo y NormalizarDocumento escriben cada dato siempre igual, así el mismo dato da la
// misma huella al comprar, al buscar y al crear la cuenta.
func NormalizarCorreo(correo string) string { return strings.ToLower(strings.TrimSpace(correo)) }

func NormalizarDocumento(texto string) string { return strings.ToUpper(strings.TrimSpace(texto)) }
