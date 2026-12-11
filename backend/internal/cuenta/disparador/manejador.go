// Package disparador atiende el aviso que Cognito manda cuando una persona confirma su cuenta.
package disparador

import (
	"context"
	"errors"

	"github.com/aws/aws-lambda-go/events"
)

// Cognito usa el mismo disparador al cambiar una contraseña olvidada; solo el registro crea perfil.
const confirmacionDeRegistro = "PostConfirmation_ConfirmSignUp"

var errSinSub = errors.New("el aviso de Cognito llegó sin el sub de la cuenta")

type Confirmacion interface {
	Confirmar(ctx context.Context, usuario string) error
}

type Manejador struct {
	confirmacion Confirmacion
}

func NuevoManejador(confirmacion Confirmacion) *Manejador {
	return &Manejador{confirmacion: confirmacion}
}

// Manejar devuelve el error tal cual: así Cognito no da la cuenta por confirmada y la API puede
// volver a intentarlo.
func (m *Manejador) Manejar(ctx context.Context, e events.CognitoEventUserPoolsPostConfirmation) (events.CognitoEventUserPoolsPostConfirmation, error) {
	if e.TriggerSource != confirmacionDeRegistro {
		return e, nil
	}
	usuario := e.Request.UserAttributes["sub"]
	if usuario == "" {
		return e, errSinSub
	}
	if err := m.confirmacion.Confirmar(ctx, usuario); err != nil {
		return e, err
	}
	return e, nil
}
