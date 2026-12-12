package proveedor

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/andr2116d/puriy/backend/internal/comprobante/dominio"
	peru "github.com/andr2116d/puriy/backend/internal/peru/dominio"
)

var (
	ErrSinCredencial = errors.New("falta la credencial del proveedor de comprobantes")
	// ErrNoDisponible es la respuesta 503 del proveedor: SUNAT o el proveedor están caídos y hay
	// que reintentar más tarde.
	ErrNoDisponible = errors.New("el proveedor de comprobantes no está disponible (503)")
)

// razonSocialDePrueba es lo que el simulado responde al consultar cualquier RUC.
const razonSocialDePrueba = "EMPRESA DE PRUEBA S.A.C."

var nombres = map[dominio.Tipo]string{dominio.Boleta: "La Boleta", dominio.Factura: "La Factura", dominio.NotaCredito: "La Nota de Credito"}

// Simulado responde como un proveedor autorizado sin enviar nada a SUNAT. Recuerda lo que aceptó,
// así un reenvío del mismo comprobante recibe la misma constancia, como en un proveedor real.
type Simulado struct {
	caido     bool
	ahora     func() time.Time
	candado   sync.Mutex
	aceptados map[string]dominio.Archivos
}

// NuevoSimulado pide la credencial aunque no la use, para que el entorno la configure igual que
// para un proveedor real. Con caido en true responde siempre 503.
func NuevoSimulado(credencial string, caido bool, ahora func() time.Time) (*Simulado, error) {
	if credencial == "" {
		return nil, ErrSinCredencial
	}
	return &Simulado{caido: caido, ahora: ahora, aceptados: map[string]dominio.Archivos{}}, nil
}

func (s *Simulado) Emitir(_ context.Context, c dominio.Comprobante) (dominio.Archivos, error) {
	if s.caido {
		return dominio.Archivos{}, ErrNoDisponible
	}
	s.candado.Lock()
	defer s.candado.Unlock()
	if archivos, ok := s.aceptados[c.Codigo()]; ok {
		return archivos, nil
	}
	razonSocial := ""
	if c.Tipo == dominio.Factura {
		razonSocial = razonSocialDePrueba
	}
	documento, err := XML(c, razonSocial)
	if err != nil {
		return dominio.Archivos{}, err
	}
	constancia, err := Constancia(c, s.ahora())
	if err != nil {
		return dominio.Archivos{}, err
	}
	archivos := dominio.Archivos{PDF: PDF(c, razonSocial), XML: documento, Constancia: constancia}
	s.aceptados[c.Codigo()] = archivos
	return archivos, nil
}

type respuesta struct {
	Referencia string `xml:"cbc:ReferenceID"`
	Codigo     string `xml:"cbc:ResponseCode"`
	Detalle    string `xml:"cbc:Description"`
}

type constancia struct {
	XMLName   xml.Name  `xml:"ApplicationResponse"`
	Espacio   string    `xml:"xmlns,attr"`
	CAC       string    `xml:"xmlns:cac,attr"`
	CBC       string    `xml:"xmlns:cbc,attr"`
	Version   string    `xml:"cbc:UBLVersionID"`
	ID        string    `xml:"cbc:ID"`
	Fecha     string    `xml:"cbc:IssueDate"`
	Hora      string    `xml:"cbc:IssueTime"`
	Respuesta respuesta `xml:"cac:DocumentResponse>cac:Response"`
}

// Constancia arma la constancia de recepción (CDR) con la que SUNAT acepta el comprobante: el
// código 0 es «aceptado».
func Constancia(c dominio.Comprobante, aceptado time.Time) ([]byte, error) {
	en := aceptado.In(peru.Lima())
	datos, err := xml.MarshalIndent(constancia{
		Espacio: "urn:oasis:names:specification:ubl:schema:xsd:ApplicationResponse-2", CAC: espacioCAC, CBC: espacioCBC,
		Version: "2.0", ID: en.Format("20060102150405"), Fecha: en.Format(time.DateOnly), Hora: en.Format(time.TimeOnly),
		Respuesta: respuesta{Referencia: c.Codigo(), Codigo: "0", Detalle: fmt.Sprintf("%s numero %s, ha sido aceptada", nombres[c.Tipo], c.Codigo())},
	}, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("armar la constancia de %s: %w", c.Codigo(), err)
	}
	return append([]byte(xml.Header), datos...), nil
}
