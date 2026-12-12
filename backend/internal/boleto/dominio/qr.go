package dominio

import (
	"encoding/base64"
	"errors"
	"strings"
)

// largoMaximoQR deja holgura sobre el identificador y una firma de curva elíptica, y corta lo que no
// puede ser un boleto antes de verificarlo.
const largoMaximoQR = 256

var ErrQRInvalido = errors.New("el QR no tiene la forma de un boleto de Puriy")

// ContenidoQR une el identificador del boleto con su firma. No lleva datos de la persona: quien
// escanea solo puede comprobar que Puriy emitió ese boleto.
func ContenidoQR(identificador string, firma []byte) string {
	return identificador + "." + base64.RawURLEncoding.EncodeToString(firma)
}

// LeerQR separa el identificador y la firma. No dice si la firma es válida: eso lo decide la llave.
func LeerQR(qr string) (identificador string, firma []byte, err error) {
	if len(qr) > largoMaximoQR {
		return "", nil, ErrQRInvalido
	}
	identificador, codificada, hay := strings.Cut(strings.TrimSpace(qr), ".")
	if !hay || identificador == "" || codificada == "" {
		return "", nil, ErrQRInvalido
	}
	firma, err = base64.RawURLEncoding.DecodeString(codificada)
	if err != nil {
		return "", nil, ErrQRInvalido
	}
	return identificador, firma, nil
}
