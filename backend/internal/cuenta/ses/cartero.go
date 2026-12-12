// Package ses manda con Amazon SES los correos a los pasajeros desde el subdominio de cada entorno.
package ses

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sesv2"
	"github.com/aws/aws-sdk-go-v2/service/sesv2/types"

	"github.com/andr2116d/puriy/backend/internal/cuenta/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/cuenta/dominio"
)

var _ aplicacion.Cartero = (*Cartero)(nil)

type Cliente interface {
	SendEmail(ctx context.Context, pedido *sesv2.SendEmailInput, opciones ...func(*sesv2.Options)) (*sesv2.SendEmailOutput, error)
}

type Cartero struct {
	cliente   Cliente
	remitente string
}

// NuevoCartero recibe la dirección que el rol de la API puede usar como remitente; SES rechaza
// cualquier otra.
func NuevoCartero(cliente Cliente, remitente string) *Cartero {
	return &Cartero{cliente: cliente, remitente: remitente}
}

func (c *Cartero) MandarCodigo(ctx context.Context, correo, codigo string) error {
	minutos := int(dominio.VigenciaCodigo.Minutes())
	texto := fmt.Sprintf("Tu código para confirmar el correo de tu cuenta de Puriy es %s.\n\n"+
		"Vence en %d minutos. Si no creaste una cuenta, ignora este correo.\n", codigo, minutos)
	_, err := c.cliente.SendEmail(ctx, &sesv2.SendEmailInput{
		FromEmailAddress: aws.String("Puriy <" + c.remitente + ">"),
		Destination:      &types.Destination{ToAddresses: []string{correo}},
		Content: &types.EmailContent{Simple: &types.Message{
			Subject: &types.Content{Data: aws.String("Tu código de Puriy: " + codigo), Charset: aws.String("UTF-8")},
			Body:    &types.Body{Text: &types.Content{Data: aws.String(texto), Charset: aws.String("UTF-8")}},
		}},
	})
	if err != nil {
		return fmt.Errorf("mandar el código por correo: %w", err)
	}
	return nil
}
