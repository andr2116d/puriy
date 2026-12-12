package cognito

import (
	"bytes"
	"context"
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/andr2116d/puriy/backend/internal/acceso/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/acceso/dominio"
)

var _ aplicacion.Verificador = (*Verificador)(nil)

// Emisor es un grupo de usuarios de Cognito cuyos tokens se aceptan.
type Emisor struct {
	// URL es el emisor tal como aparece en el campo iss del token.
	URL string
	// URLLlaves es de donde se descargan sus llaves públicas.
	URLLlaves string
	ClienteID string
	// Personal indica que el rol sale de los grupos del token; si no, la persona es pasajera.
	Personal bool
}

type emisorConLlaves struct {
	Emisor
	llavero *llavero
}

// Verificador revisa los tokens de acceso de Cognito sin llamarlo en cada pedido. Es seguro para
// uso concurrente.
type Verificador struct {
	emisores map[string]*emisorConLlaves
	ahora    func() time.Time
}

func NuevoVerificador(emisores []Emisor, cliente *http.Client, ahora func() time.Time) *Verificador {
	v := &Verificador{emisores: make(map[string]*emisorConLlaves, len(emisores)), ahora: ahora}
	for _, e := range emisores {
		v.emisores[e.URL] = &emisorConLlaves{Emisor: e, llavero: &llavero{url: e.URLLlaves, cliente: cliente}}
	}
	return v
}

type cabecera struct {
	Alg string `json:"alg"`
	Kid string `json:"kid"`
}

type datos struct {
	Sub      string   `json:"sub"`
	Iss      string   `json:"iss"`
	ClientID string   `json:"client_id"`
	TokenUse string   `json:"token_use"`
	Exp      *int64   `json:"exp"`
	Grupos   []string `json:"cognito:groups"`
}

// Verificar devuelve la identidad del token. Falla con dominio.ErrSinSesion si la firma, el emisor,
// el cliente, el tipo o el vencimiento no son los esperados.
func (v *Verificador) Verificar(ctx context.Context, token string) (dominio.Identidad, error) {
	partes := strings.Split(token, ".")
	if len(partes) != 3 || partes[0] == "" || partes[1] == "" || partes[2] == "" {
		return dominio.Identidad{}, fmt.Errorf("token mal formado: %w", dominio.ErrSinSesion)
	}
	var c cabecera
	if err := decodificar(partes[0], &c); err != nil || c.Alg != "RS256" || c.Kid == "" {
		return dominio.Identidad{}, fmt.Errorf("cabecera no aceptada: %w", dominio.ErrSinSesion)
	}
	var d datos
	if err := decodificar(partes[1], &d); err != nil {
		return dominio.Identidad{}, fmt.Errorf("datos ilegibles: %w", dominio.ErrSinSesion)
	}
	emisor, ok := v.emisores[d.Iss]
	if !ok {
		return dominio.Identidad{}, fmt.Errorf("emisor desconocido: %w", dominio.ErrSinSesion)
	}

	llave, err := emisor.llavero.llave(ctx, c.Kid, v.ahora())
	if err != nil {
		return dominio.Identidad{}, err
	}
	if err := revisarFirma(llave, partes); err != nil {
		return dominio.Identidad{}, err
	}

	switch {
	case d.TokenUse != "access":
		return dominio.Identidad{}, fmt.Errorf("no es un token de acceso: %w", dominio.ErrSinSesion)
	case d.ClientID != emisor.ClienteID:
		return dominio.Identidad{}, fmt.Errorf("cliente ajeno: %w", dominio.ErrSinSesion)
	case d.Exp == nil || !v.ahora().Before(time.Unix(*d.Exp, 0)):
		return dominio.Identidad{}, fmt.Errorf("token vencido: %w", dominio.ErrSinSesion)
	case d.Sub == "":
		return dominio.Identidad{}, fmt.Errorf("token sin usuario: %w", dominio.ErrSinSesion)
	}

	identidad := dominio.Identidad{UsuarioID: d.Sub, Rol: dominio.Pasajero}
	if emisor.Personal {
		identidad.Rol, _ = dominio.RolDelPersonal(d.Grupos)
	}
	return identidad, nil
}

func revisarFirma(llave *rsa.PublicKey, partes []string) error {
	firma, err := base64.RawURLEncoding.DecodeString(partes[2])
	if err != nil {
		return fmt.Errorf("firma ilegible: %w", dominio.ErrSinSesion)
	}
	resumen := sha256.Sum256([]byte(partes[0] + "." + partes[1]))
	if err := rsa.VerifyPKCS1v15(llave, crypto.SHA256, resumen[:], firma); err != nil {
		return fmt.Errorf("firma inválida: %w", dominio.ErrSinSesion)
	}
	return nil
}

func decodificar(parte string, destino any) error {
	crudo, err := base64.RawURLEncoding.DecodeString(parte)
	if err != nil {
		return fmt.Errorf("base64: %w", err)
	}
	decodificador := json.NewDecoder(bytes.NewReader(crudo))
	if err := decodificador.Decode(destino); err != nil {
		return fmt.Errorf("json: %w", err)
	}
	return nil
}
