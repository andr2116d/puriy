package disparador_test

import (
	"context"
	"errors"
	"testing"

	"github.com/aws/aws-lambda-go/events"

	"github.com/andr2116d/puriy/backend/internal/cuenta/disparador"
)

type confirmacionDePrueba struct {
	usuarios []string
	err      error
}

func (c *confirmacionDePrueba) Confirmar(_ context.Context, usuario string) error {
	c.usuarios = append(c.usuarios, usuario)
	return c.err
}

func evento(origen, sub string) events.CognitoEventUserPoolsPostConfirmation {
	var e events.CognitoEventUserPoolsPostConfirmation
	e.TriggerSource = origen
	e.UserName = "ana@correo.pe"
	e.Request.UserAttributes = map[string]string{"sub": sub, "email": "ana@correo.pe"}
	return e
}

func TestManejar(t *testing.T) {
	t.Run("al confirmar el registro crea el perfil del sub y devuelve el evento", func(t *testing.T) {
		confirmacion := &confirmacionDePrueba{}
		entrada := evento("PostConfirmation_ConfirmSignUp", "sub-ana")

		salida, err := disparador.NuevoManejador(confirmacion).Manejar(t.Context(), entrada)

		if err != nil || len(confirmacion.usuarios) != 1 || confirmacion.usuarios[0] != "sub-ana" {
			t.Errorf("Manejar() = %v, usuarios = %v; quiere sub-ana", err, confirmacion.usuarios)
		}
		if salida.UserName != entrada.UserName {
			t.Error("Cognito espera recibir el mismo evento de vuelta")
		}
	})

	t.Run("al cambiar la contraseña olvidada no hace nada", func(t *testing.T) {
		confirmacion := &confirmacionDePrueba{}
		if _, err := disparador.NuevoManejador(confirmacion).Manejar(t.Context(), evento("PostConfirmation_ConfirmForgotPassword", "sub-ana")); err != nil || len(confirmacion.usuarios) != 0 {
			t.Errorf("Manejar() = %v, usuarios = %v; quiere nada", err, confirmacion.usuarios)
		}
	})

	t.Run("sin sub falla en lugar de crear un perfil sin dueño", func(t *testing.T) {
		if _, err := disparador.NuevoManejador(&confirmacionDePrueba{}).Manejar(t.Context(), evento("PostConfirmation_ConfirmSignUp", "")); err == nil {
			t.Error("Manejar() = nil, quiere un error")
		}
	})

	t.Run("si la base falla devuelve el error para que Cognito no confirme", func(t *testing.T) {
		caida := errors.New("base caída")
		if _, err := disparador.NuevoManejador(&confirmacionDePrueba{err: caida}).Manejar(t.Context(), evento("PostConfirmation_ConfirmSignUp", "sub-ana")); !errors.Is(err, caida) {
			t.Errorf("Manejar() = %v, quiere el error de la base", err)
		}
	})
}
