// Package ses manda con Amazon SES el correo de la venta, con sus boletos y su comprobante adjuntos.
package ses

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"mime"
	"mime/multipart"
	"mime/quotedprintable"
	"net/mail"
	"net/textproto"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sesv2"
	"github.com/aws/aws-sdk-go-v2/service/sesv2/types"

	"github.com/andr2116d/puriy/backend/internal/correo/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/correo/dominio"
)

// largoDeLinea es el que piden los programas de correo para el base64 de los adjuntos.
const largoDeLinea = 76

type Cliente interface {
	SendEmail(ctx context.Context, pedido *sesv2.SendEmailInput, opciones ...func(*sesv2.Options)) (*sesv2.SendEmailOutput, error)
}

type Cartero struct {
	cliente       Cliente
	remitente     string
	configuracion string
}

// NuevoCartero recibe la dirección que el rol puede usar como remitente, porque SES rechaza
// cualquier otra, y el configuration set que exige TLS y avisa los rebotes. En local no hay
// configuration set y va vacío.
func NuevoCartero(cliente Cliente, remitente, configuracion string) *Cartero {
	return &Cartero{cliente: cliente, remitente: remitente, configuracion: configuracion}
}

// Mandar arma el mensaje entero, con los adjuntos, porque SES solo los acepta dentro de un mensaje
// MIME ya armado.
func (c *Cartero) Mandar(ctx context.Context, correo dominio.Correo) error {
	para, err := mail.ParseAddress(correo.Para)
	if err != nil {
		return fmt.Errorf("leer el destinatario del correo: %w", err)
	}
	remitente := "Puriy <" + c.remitente + ">"
	crudo, err := armar(remitente, para.String(), correo)
	if err != nil {
		return fmt.Errorf("armar el correo: %w", err)
	}
	pedido := &sesv2.SendEmailInput{
		FromEmailAddress: aws.String(remitente),
		Destination:      &types.Destination{ToAddresses: []string{para.Address}},
		Content:          &types.EmailContent{Raw: &types.RawMessage{Data: crudo}},
	}
	if c.configuracion != "" {
		pedido.ConfigurationSetName = aws.String(c.configuracion)
	}
	_, err = c.cliente.SendEmail(ctx, pedido)
	// El texto de SES nombra la dirección rechazada, así que no se copia: los logs no llevan datos de
	// personas.
	var rechazo *types.MessageRejected
	if errors.As(err, &rechazo) {
		return fmt.Errorf("mandar el correo de la venta: %w", aplicacion.ErrCorreoRechazado)
	}
	if err != nil {
		return fmt.Errorf("mandar el correo de la venta: %w", err)
	}
	return nil
}

func armar(remitente, para string, correo dominio.Correo) ([]byte, error) {
	var mensaje bytes.Buffer
	partes := multipart.NewWriter(&mensaje)
	cabeceras := []struct{ nombre, valor string }{
		{"From", remitente},
		{"To", para},
		{"Subject", mime.QEncoding.Encode("UTF-8", correo.Asunto)},
		{"MIME-Version", "1.0"},
		{"Content-Type", mime.FormatMediaType("multipart/mixed", map[string]string{"boundary": partes.Boundary()})},
	}
	var encabezado bytes.Buffer
	for _, c := range cabeceras {
		fmt.Fprintf(&encabezado, "%s: %s\r\n", c.nombre, c.valor)
	}
	encabezado.WriteString("\r\n")

	if err := escribirTexto(partes, correo.Texto); err != nil {
		return nil, err
	}
	for _, adjunto := range correo.Adjuntos {
		if err := escribirAdjunto(partes, adjunto); err != nil {
			return nil, err
		}
	}
	if err := partes.Close(); err != nil {
		return nil, err
	}
	return append(encabezado.Bytes(), mensaje.Bytes()...), nil
}

func escribirTexto(partes *multipart.Writer, texto string) error {
	parte, err := partes.CreatePart(textproto.MIMEHeader{
		"Content-Type":              {"text/plain; charset=UTF-8"},
		"Content-Transfer-Encoding": {"quoted-printable"},
	})
	if err != nil {
		return err
	}
	escritor := quotedprintable.NewWriter(parte)
	if _, err := escritor.Write([]byte(texto)); err != nil {
		return err
	}
	return escritor.Close()
}

func escribirAdjunto(partes *multipart.Writer, adjunto dominio.Adjunto) error {
	parte, err := partes.CreatePart(textproto.MIMEHeader{
		"Content-Type":              {mime.FormatMediaType(adjunto.Tipo, map[string]string{"name": adjunto.Nombre})},
		"Content-Disposition":       {mime.FormatMediaType("attachment", map[string]string{"filename": adjunto.Nombre})},
		"Content-Transfer-Encoding": {"base64"},
	})
	if err != nil {
		return err
	}
	codificado := base64.StdEncoding.EncodeToString(adjunto.Contenido)
	for inicio := 0; inicio < len(codificado); inicio += largoDeLinea {
		fin := min(inicio+largoDeLinea, len(codificado))
		if _, err := fmt.Fprintf(parte, "%s\r\n", codificado[inicio:fin]); err != nil {
			return err
		}
	}
	return nil
}
