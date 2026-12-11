// Package appsync publica los cambios de asientos en AppSync Events, un canal por salida.
package appsync

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	v4 "github.com/aws/aws-sdk-go-v2/aws/signer/v4"
)

type Publicador struct {
	cliente      *http.Client
	url          string
	region       string
	credenciales aws.CredentialsProvider
	firmante     *v4.Signer
	ahora        func() time.Time
}

// NuevoPublicador recibe la dirección HTTP de la API de eventos, terminada en /event.
func NuevoPublicador(cliente *http.Client, url, region string, credenciales aws.CredentialsProvider, ahora func() time.Time) *Publicador {
	return &Publicador{cliente: cliente, url: url, region: region, credenciales: credenciales, firmante: v4.NewSigner(), ahora: ahora}
}

// Publicar envía el cambio al canal salidas/<id>, firmado con el rol de quien publica.
func (p *Publicador) Publicar(ctx context.Context, salidaID int64, datos []byte) error {
	if err := p.publicar(ctx, salidaID, datos); err != nil {
		return fmt.Errorf("publicar en el canal de la salida %d: %w", salidaID, err)
	}
	return nil
}

func (p *Publicador) publicar(ctx context.Context, salidaID int64, datos []byte) error {
	cuerpo, err := json.Marshal(struct {
		Canal   string   `json:"channel"`
		Eventos []string `json:"events"`
	}{Canal: fmt.Sprintf("salidas/%d", salidaID), Eventos: []string{string(datos)}})
	if err != nil {
		return err
	}
	pedido, err := http.NewRequestWithContext(ctx, http.MethodPost, p.url, bytes.NewReader(cuerpo))
	if err != nil {
		return err
	}
	pedido.Header.Set("Content-Type", "application/json")
	credenciales, err := p.credenciales.Retrieve(ctx)
	if err != nil {
		return err
	}
	huella := sha256.Sum256(cuerpo)
	if err := p.firmante.SignHTTP(ctx, credenciales, pedido, hex.EncodeToString(huella[:]), "appsync", p.region, p.ahora()); err != nil {
		return err
	}
	respuesta, err := p.cliente.Do(pedido)
	if err != nil {
		return err
	}
	defer func() { _ = respuesta.Body.Close() }()
	if respuesta.StatusCode != http.StatusOK {
		return fmt.Errorf("AppSync respondió %d", respuesta.StatusCode)
	}
	var resultado struct {
		Fallidos []json.RawMessage `json:"failed"`
	}
	if err := json.NewDecoder(respuesta.Body).Decode(&resultado); err != nil {
		return fmt.Errorf("leer la respuesta de AppSync: %w", err)
	}
	if len(resultado.Fallidos) > 0 {
		return fmt.Errorf("AppSync no entregó el evento: %s", resultado.Fallidos[0])
	}
	return nil
}
