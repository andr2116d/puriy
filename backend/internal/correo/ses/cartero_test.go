package ses_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net/mail"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/sesv2"
	"github.com/aws/aws-sdk-go-v2/service/sesv2/types"
	"github.com/google/go-cmp/cmp"

	"github.com/andr2116d/puriy/backend/internal/correo/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/correo/dominio"
	"github.com/andr2116d/puriy/backend/internal/correo/ses"
)

var _ aplicacion.Cartero = (*ses.Cartero)(nil)

type clienteDePrueba struct {
	pedido *sesv2.SendEmailInput
	err    error
}

func (c *clienteDePrueba) SendEmail(_ context.Context, pedido *sesv2.SendEmailInput, _ ...func(*sesv2.Options)) (*sesv2.SendEmailOutput, error) {
	c.pedido = pedido
	return &sesv2.SendEmailOutput{}, c.err
}

func correoDePrueba() dominio.Correo {
	return dominio.Correo{
		Para:   "ana@correo.pe",
		Asunto: "Tus boletos de Puriy: Trujillo a Lima, reserva ABC234",
		Texto:  "Tu compra está confirmada.\nAsiento 14: Ana Quispe, DNI ****5678\n",
		Adjuntos: []dominio.Adjunto{
			{Nombre: "boleto-asiento-14.pdf", Tipo: "application/pdf", Contenido: []byte("%PDF boleto")},
			{Nombre: "boleta-B001-23.pdf", Tipo: "application/pdf", Contenido: []byte("%PDF boleta")},
		},
	}
}

type parte struct {
	tipo, nombre, contenido string
}

// leer abre el mensaje como lo haría un programa de correo.
func leer(t *testing.T, crudo []byte) (*mail.Message, []parte) {
	t.Helper()
	mensaje, err := mail.ReadMessage(bytes.NewReader(crudo))
	if err != nil {
		t.Fatalf("mail.ReadMessage() = %v", err)
	}
	tipo, parametros, err := mime.ParseMediaType(mensaje.Header.Get("Content-Type"))
	if err != nil || tipo != "multipart/mixed" {
		t.Fatalf("Content-Type = %q, %v; quiere multipart/mixed", tipo, err)
	}
	lector := multipart.NewReader(mensaje.Body, parametros["boundary"])
	var partes []parte
	for {
		p, err := lector.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatalf("NextPart() = %v", err)
		}
		var cuerpo io.Reader = p
		if p.Header.Get("Content-Transfer-Encoding") == "base64" {
			cuerpo = base64.NewDecoder(base64.StdEncoding, p)
		}
		contenido, err := io.ReadAll(cuerpo)
		if err != nil {
			t.Fatalf("leer la parte: %v", err)
		}
		tipoParte, _, _ := mime.ParseMediaType(p.Header.Get("Content-Type"))
		// Un correo separa las líneas con CRLF; para comparar con el texto se vuelven a LF.
		texto := strings.ReplaceAll(string(contenido), "\r\n", "\n")
		partes = append(partes, parte{tipo: tipoParte, nombre: p.FileName(), contenido: texto})
	}
	return mensaje, partes
}

func TestMandar(t *testing.T) {
	t.Run("manda un solo correo con el texto y los adjuntos, desde el remitente del entorno", func(t *testing.T) {
		cliente := &clienteDePrueba{}
		cartero := ses.NuevoCartero(cliente, "no-reply@dev.puriy.pe", "puriy-project-dev-correo")

		if err := cartero.Mandar(t.Context(), correoDePrueba()); err != nil {
			t.Fatalf("Mandar() = %v", err)
		}
		pedido := cliente.pedido
		if aws.ToString(pedido.FromEmailAddress) != "Puriy <no-reply@dev.puriy.pe>" || aws.ToString(pedido.ConfigurationSetName) != "puriy-project-dev-correo" {
			t.Errorf("remitente %q, configuration set %q", aws.ToString(pedido.FromEmailAddress), aws.ToString(pedido.ConfigurationSetName))
		}
		if diff := cmp.Diff([]string{"ana@correo.pe"}, pedido.Destination.ToAddresses); diff != "" {
			t.Errorf("destino (-quiere +obtenido):\n%s", diff)
		}

		mensaje, partes := leer(t, pedido.Content.Raw.Data)
		asunto, err := new(mime.WordDecoder).DecodeHeader(mensaje.Header.Get("Subject"))
		if err != nil || asunto != correoDePrueba().Asunto {
			t.Errorf("Subject = %q, %v", asunto, err)
		}
		quiere := []parte{
			{tipo: "text/plain", contenido: correoDePrueba().Texto},
			{tipo: "application/pdf", nombre: "boleto-asiento-14.pdf", contenido: "%PDF boleto"},
			{tipo: "application/pdf", nombre: "boleta-B001-23.pdf", contenido: "%PDF boleta"},
		}
		if diff := cmp.Diff(quiere, partes, cmp.AllowUnexported(parte{})); diff != "" {
			t.Errorf("partes (-quiere +obtenido):\n%s", diff)
		}
	})

	t.Run("sin configuration set, como en local, no nombra ninguno", func(t *testing.T) {
		cliente := &clienteDePrueba{}
		if err := ses.NuevoCartero(cliente, "no-reply@puriy.local", "").Mandar(t.Context(), correoDePrueba()); err != nil {
			t.Fatalf("Mandar() = %v", err)
		}
		if cliente.pedido.ConfigurationSetName != nil {
			t.Errorf("configuration set = %q, quiere ninguno", aws.ToString(cliente.pedido.ConfigurationSetName))
		}
	})

	t.Run("un destinatario con salto de línea no agrega cabeceras", func(t *testing.T) {
		correo := correoDePrueba()
		correo.Para = "ana@correo.pe\r\nBcc: otro@correo.pe"
		if err := ses.NuevoCartero(&clienteDePrueba{}, "no-reply@dev.puriy.pe", "").Mandar(t.Context(), correo); err == nil {
			t.Error("Mandar() = nil, quiere un error por el destinatario inválido")
		}
	})

	t.Run("si SES rechaza el destinatario, avisa que reintentar no sirve", func(t *testing.T) {
		rechazo := &types.MessageRejected{Message: aws.String("Email address is not verified: ana@correo.pe")}
		err := ses.NuevoCartero(&clienteDePrueba{err: rechazo}, "no-reply@dev.puriy.pe", "").Mandar(t.Context(), correoDePrueba())
		if !errors.Is(err, aplicacion.ErrCorreoRechazado) {
			t.Errorf("Mandar() = %v, quiere ErrCorreoRechazado", err)
		}
		if strings.Contains(err.Error(), "ana@correo.pe") {
			t.Errorf("Mandar() = %v, no debe nombrar la dirección: el error termina en los logs", err)
		}
	})

	t.Run("si SES falla lo dice", func(t *testing.T) {
		caido := errors.New("ses caído")
		err := ses.NuevoCartero(&clienteDePrueba{err: caido}, "no-reply@dev.puriy.pe", "").Mandar(t.Context(), correoDePrueba())
		if !errors.Is(err, caido) {
			t.Errorf("Mandar() = %v, quiere el error de SES", err)
		}
	})

	t.Run("las líneas del mensaje no pasan de 998 caracteres", func(t *testing.T) {
		correo := correoDePrueba()
		correo.Adjuntos[0].Contenido = bytes.Repeat([]byte("x"), 10_000)
		cliente := &clienteDePrueba{}
		if err := ses.NuevoCartero(cliente, "no-reply@dev.puriy.pe", "").Mandar(t.Context(), correo); err != nil {
			t.Fatalf("Mandar() = %v", err)
		}
		for _, linea := range strings.Split(string(cliente.pedido.Content.Raw.Data), "\r\n") {
			if len(linea) > 998 {
				t.Fatalf("línea de %d caracteres", len(linea))
			}
		}
	})
}
