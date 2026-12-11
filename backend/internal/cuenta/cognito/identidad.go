// Package cognito crea, confirma y borra las cuentas de los pasajeros en su grupo de usuarios.
package cognito

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	cip "github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider"
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider/types"

	"github.com/andr2116d/puriy/backend/internal/cuenta/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/cuenta/dominio"
)

var _ aplicacion.Identidad = (*Identidad)(nil)

// Cliente es la parte del cliente de Cognito que usa la identidad.
type Cliente interface {
	SignUp(ctx context.Context, pedido *cip.SignUpInput, opciones ...func(*cip.Options)) (*cip.SignUpOutput, error)
	AdminGetUser(ctx context.Context, pedido *cip.AdminGetUserInput, opciones ...func(*cip.Options)) (*cip.AdminGetUserOutput, error)
	AdminDeleteUser(ctx context.Context, pedido *cip.AdminDeleteUserInput, opciones ...func(*cip.Options)) (*cip.AdminDeleteUserOutput, error)
	AdminConfirmSignUp(ctx context.Context, pedido *cip.AdminConfirmSignUpInput, opciones ...func(*cip.Options)) (*cip.AdminConfirmSignUpOutput, error)
	AdminUpdateUserAttributes(ctx context.Context, pedido *cip.AdminUpdateUserAttributesInput, opciones ...func(*cip.Options)) (*cip.AdminUpdateUserAttributesOutput, error)
}

type Identidad struct {
	cliente Cliente
	grupo   string
	web     string
}

// NuevaIdentidad recibe el ID del grupo de usuarios de los pasajeros y el del cliente de la web,
// con el que la persona después inicia sesión.
func NuevaIdentidad(cliente Cliente, grupo, clienteWeb string) *Identidad {
	return &Identidad{cliente: cliente, grupo: grupo, web: clienteWeb}
}

// Estado devuelve el sub de la cuenta, porque el nombre de usuario es el correo y los registros se
// guardan con el sub.
func (i *Identidad) Estado(ctx context.Context, correo string) (aplicacion.EstadoCuenta, string, error) {
	usuario, err := i.cliente.AdminGetUser(ctx, &cip.AdminGetUserInput{UserPoolId: aws.String(i.grupo), Username: aws.String(correo)})
	var noExiste *types.UserNotFoundException
	if errors.As(err, &noExiste) {
		return aplicacion.SinCuenta, "", nil
	}
	if err != nil {
		return aplicacion.SinCuenta, "", fmt.Errorf("consultar la cuenta en Cognito: %w", err)
	}
	estado := aplicacion.Confirmada
	if usuario.UserStatus == types.UserStatusTypeUnconfirmed {
		estado = aplicacion.SinConfirmar
	}
	return estado, sub(usuario.UserAttributes), nil
}

func sub(atributos []types.AttributeType) string {
	for _, a := range atributos {
		if aws.ToString(a.Name) == "sub" {
			return aws.ToString(a.Value)
		}
	}
	return ""
}

func (i *Identidad) Registrar(ctx context.Context, correo, contrasena string) (string, error) {
	salida, err := i.cliente.SignUp(ctx, &cip.SignUpInput{
		ClientId:       aws.String(i.web),
		Username:       aws.String(correo),
		Password:       aws.String(contrasena),
		UserAttributes: []types.AttributeType{{Name: aws.String("email"), Value: aws.String(correo)}},
	})
	var existe *types.UsernameExistsException
	var debil *types.InvalidPasswordException
	switch {
	case errors.As(err, &existe):
		return "", dominio.ErrCorreoRegistrado
	case errors.As(err, &debil):
		return "", dominio.DatosInvalidos{"contrasena": dominio.ErrContrasenaDebil}
	case err != nil:
		return "", fmt.Errorf("crear la cuenta en Cognito: %w", err)
	}
	return aws.ToString(salida.UserSub), nil
}

func (i *Identidad) Borrar(ctx context.Context, correo string) error {
	_, err := i.cliente.AdminDeleteUser(ctx, &cip.AdminDeleteUserInput{UserPoolId: aws.String(i.grupo), Username: aws.String(correo)})
	var noExiste *types.UserNotFoundException
	if err != nil && !errors.As(err, &noExiste) {
		return fmt.Errorf("borrar la cuenta sin confirmar en Cognito: %w", err)
	}
	return nil
}

// Confirmar también marca el correo como verificado, porque sin eso Cognito no deja recuperar la
// contraseña. Si la cuenta ya estaba confirmada, como en un reintento, solo hace lo segundo.
func (i *Identidad) Confirmar(ctx context.Context, correo string) error {
	_, err := i.cliente.AdminConfirmSignUp(ctx, &cip.AdminConfirmSignUpInput{UserPoolId: aws.String(i.grupo), Username: aws.String(correo)})
	var yaConfirmada *types.NotAuthorizedException
	var rechazo *types.UserLambdaValidationException
	switch {
	case errors.As(err, &rechazo) && strings.Contains(aws.ToString(rechazo.Message), dominio.ErrDocumentoRegistrado.Error()):
		return dominio.ErrDocumentoRegistrado
	case errors.As(err, &yaConfirmada) && strings.Contains(aws.ToString(yaConfirmada.Message), "CONFIRMED"):
	case err != nil:
		return fmt.Errorf("confirmar la cuenta en Cognito: %w", err)
	}
	_, err = i.cliente.AdminUpdateUserAttributes(ctx, &cip.AdminUpdateUserAttributesInput{
		UserPoolId:     aws.String(i.grupo),
		Username:       aws.String(correo),
		UserAttributes: []types.AttributeType{{Name: aws.String("email_verified"), Value: aws.String("true")}},
	})
	if err != nil {
		return fmt.Errorf("marcar el correo como verificado: %w", err)
	}
	return nil
}
