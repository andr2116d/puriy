package cognito_test

import (
	"context"
	"errors"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	cip "github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider"
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider/types"

	"github.com/andr2116d/puriy/backend/internal/cuenta/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/cuenta/cognito"
	"github.com/andr2116d/puriy/backend/internal/cuenta/dominio"
)

type clienteDePrueba struct {
	usuario      *cip.AdminGetUserOutput
	errUsuario   error
	errRegistro  error
	errConfirmar error
	errBorrar    error
	registro     *cip.SignUpInput
	confirmados  []string
	atributos    *cip.AdminUpdateUserAttributesInput
	borrados     []string
}

func (c *clienteDePrueba) SignUp(_ context.Context, pedido *cip.SignUpInput, _ ...func(*cip.Options)) (*cip.SignUpOutput, error) {
	c.registro = pedido
	if c.errRegistro != nil {
		return nil, c.errRegistro
	}
	return &cip.SignUpOutput{UserSub: aws.String("sub-ana")}, nil
}

func (c *clienteDePrueba) AdminGetUser(context.Context, *cip.AdminGetUserInput, ...func(*cip.Options)) (*cip.AdminGetUserOutput, error) {
	return c.usuario, c.errUsuario
}

func (c *clienteDePrueba) AdminDeleteUser(_ context.Context, pedido *cip.AdminDeleteUserInput, _ ...func(*cip.Options)) (*cip.AdminDeleteUserOutput, error) {
	c.borrados = append(c.borrados, aws.ToString(pedido.Username))
	return &cip.AdminDeleteUserOutput{}, c.errBorrar
}

func (c *clienteDePrueba) AdminConfirmSignUp(_ context.Context, pedido *cip.AdminConfirmSignUpInput, _ ...func(*cip.Options)) (*cip.AdminConfirmSignUpOutput, error) {
	if c.errConfirmar != nil {
		return nil, c.errConfirmar
	}
	c.confirmados = append(c.confirmados, aws.ToString(pedido.Username))
	return &cip.AdminConfirmSignUpOutput{}, nil
}

func (c *clienteDePrueba) AdminUpdateUserAttributes(_ context.Context, pedido *cip.AdminUpdateUserAttributesInput, _ ...func(*cip.Options)) (*cip.AdminUpdateUserAttributesOutput, error) {
	c.atributos = pedido
	return &cip.AdminUpdateUserAttributesOutput{}, nil
}

func nueva(cliente *clienteDePrueba) *cognito.Identidad {
	return cognito.NuevaIdentidad(cliente, "sa-east-1_Pasajeros", "clienteweb")
}

// conSub es un usuario de Cognito con el sub que usan los tokens, distinto de su nombre, el correo.
func conSub(estado types.UserStatusType) *cip.AdminGetUserOutput {
	return &cip.AdminGetUserOutput{
		Username:       aws.String("ana@correo.pe"),
		UserStatus:     estado,
		UserAttributes: []types.AttributeType{{Name: aws.String("email"), Value: aws.String("ana@correo.pe")}, {Name: aws.String("sub"), Value: aws.String("sub-ana")}},
	}
}

func TestEstado(t *testing.T) {
	pruebas := []struct {
		nombre  string
		usuario *cip.AdminGetUserOutput
		err     error
		quiere  aplicacion.EstadoCuenta
	}{
		{nombre: "sin cuenta", err: &types.UserNotFoundException{}, quiere: aplicacion.SinCuenta},
		{nombre: "sin confirmar", usuario: conSub(types.UserStatusTypeUnconfirmed), quiere: aplicacion.SinConfirmar},
		{nombre: "confirmada", usuario: conSub(types.UserStatusTypeConfirmed), quiere: aplicacion.Confirmada},
		{nombre: "con la contraseña por cambiar también es de alguien", usuario: conSub(types.UserStatusTypeResetRequired), quiere: aplicacion.Confirmada},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			estado, usuario, err := nueva(&clienteDePrueba{usuario: p.usuario, errUsuario: p.err}).Estado(t.Context(), "ana@correo.pe")
			quiereUsuario := ""
			if p.quiere != aplicacion.SinCuenta {
				quiereUsuario = "sub-ana"
			}
			if err != nil || estado != p.quiere || usuario != quiereUsuario {
				t.Errorf("Estado() = (%v, %q, %v), quiere (%v, %q, nil)", estado, usuario, err, p.quiere, quiereUsuario)
			}
		})
	}
}

func TestRegistrarEnCognito(t *testing.T) {
	t.Run("crea el usuario con el correo y devuelve su sub", func(t *testing.T) {
		cliente := &clienteDePrueba{}
		usuario, err := nueva(cliente).Registrar(t.Context(), "ana@correo.pe", "viajes2026")

		if err != nil || usuario != "sub-ana" {
			t.Fatalf("Registrar() = (%q, %v), quiere (\"sub-ana\", nil)", usuario, err)
		}
		if aws.ToString(cliente.registro.ClientId) != "clienteweb" || aws.ToString(cliente.registro.Username) != "ana@correo.pe" {
			t.Errorf("SignUp(%+v), quiere el cliente web y el correo como usuario", cliente.registro)
		}
	})

	t.Run("un correo tomado entre la revisión y el registro", func(t *testing.T) {
		_, err := nueva(&clienteDePrueba{errRegistro: &types.UsernameExistsException{}}).Registrar(t.Context(), "ana@correo.pe", "viajes2026")
		if !errors.Is(err, dominio.ErrCorreoRegistrado) {
			t.Errorf("Registrar() = %v, quiere ErrCorreoRegistrado", err)
		}
	})

	t.Run("una contraseña que Cognito no acepta", func(t *testing.T) {
		_, err := nueva(&clienteDePrueba{errRegistro: &types.InvalidPasswordException{}}).Registrar(t.Context(), "ana@correo.pe", "viajes2026")
		var invalidos dominio.DatosInvalidos
		if !errors.As(err, &invalidos) || !errors.Is(invalidos["contrasena"], dominio.ErrContrasenaDebil) {
			t.Errorf("Registrar() = %v, quiere la contraseña marcada", err)
		}
	})
}

func TestConfirmarEnCognito(t *testing.T) {
	t.Run("confirma y marca el correo como verificado para recuperar la contraseña", func(t *testing.T) {
		cliente := &clienteDePrueba{}
		if err := nueva(cliente).Confirmar(t.Context(), "ana@correo.pe"); err != nil {
			t.Fatalf("Confirmar() = %v", err)
		}
		if len(cliente.confirmados) != 1 || cliente.atributos == nil ||
			aws.ToString(cliente.atributos.UserAttributes[0].Name) != "email_verified" || aws.ToString(cliente.atributos.UserAttributes[0].Value) != "true" {
			t.Errorf("confirmados = %v, atributos = %+v; quiere la cuenta confirmada y email_verified en true", cliente.confirmados, cliente.atributos)
		}
	})

	t.Run("una cuenta ya confirmada solo termina de marcar el correo", func(t *testing.T) {
		cliente := &clienteDePrueba{errConfirmar: &types.NotAuthorizedException{Message: aws.String("User cannot be confirmed. Current status is CONFIRMED")}}
		if err := nueva(cliente).Confirmar(t.Context(), "ana@correo.pe"); err != nil {
			t.Errorf("Confirmar() = %v, quiere nil", err)
		}
		if cliente.atributos == nil {
			t.Error("debe marcar el correo como verificado igual")
		}
	})

	t.Run("si el disparador rechaza el documento lo dice", func(t *testing.T) {
		cliente := &clienteDePrueba{errConfirmar: &types.UserLambdaValidationException{Message: aws.String("PostConfirmation failed with error ya existe una cuenta con este documento.")}}
		if err := nueva(cliente).Confirmar(t.Context(), "ana@correo.pe"); !errors.Is(err, dominio.ErrDocumentoRegistrado) {
			t.Errorf("Confirmar() = %v, quiere ErrDocumentoRegistrado", err)
		}
	})

	t.Run("si el disparador falla por la base no confirma", func(t *testing.T) {
		cliente := &clienteDePrueba{errConfirmar: &types.UnexpectedLambdaException{}}
		if err := nueva(cliente).Confirmar(t.Context(), "ana@correo.pe"); err == nil || cliente.atributos != nil {
			t.Errorf("Confirmar() = %v, quiere el error sin marcar el correo", err)
		}
	})
}

func TestBorrar(t *testing.T) {
	t.Run("una cuenta que ya no existe no es un error", func(t *testing.T) {
		if err := nueva(&clienteDePrueba{errBorrar: &types.UserNotFoundException{}}).Borrar(t.Context(), "ana@correo.pe"); err != nil {
			t.Errorf("Borrar() = %v, quiere nil", err)
		}
	})
}
