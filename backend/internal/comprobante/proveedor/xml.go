// Package proveedor simula al proveedor autorizado por SUNAT: arma el XML en UBL 2.1, la
// representación impresa en PDF y la constancia de recepción, sin salir a internet.
package proveedor

import (
	"encoding/xml"
	"fmt"
	"time"

	"github.com/andr2116d/puriy/backend/internal/comprobante/dominio"
)

// lima es la hora del Perú, que no cambia en el año. Fija evita depender de la base de husos.
var lima = time.FixedZone("PET", -5*60*60)

// codigosTipo son los tipos de comprobante del catálogo 1 de SUNAT.
var codigosTipo = map[dominio.Tipo]string{dominio.Factura: "01", dominio.Boleta: "03", dominio.NotaCredito: "07"}

const (
	espacioFactura = "urn:oasis:names:specification:ubl:schema:xsd:Invoice-2"
	espacioNota    = "urn:oasis:names:specification:ubl:schema:xsd:CreditNote-2"
	espacioCAC     = "urn:oasis:names:specification:ubl:schema:xsd:CommonAggregateComponents-2"
	espacioCBC     = "urn:oasis:names:specification:ubl:schema:xsd:CommonBasicComponents-2"
	// motivoAnulacion es «anulación de la operación» del catálogo 9 de SUNAT.
	motivoAnulacion = "01"
	// exonerado es el código 20 del catálogo 7 y la línea va con el tributo 9997 (EXO).
	exonerado = "20"
)

type monto struct {
	Moneda string `xml:"currencyID,attr"`
	Valor  string `xml:",chardata"`
}

func soles(centimos int) monto {
	return monto{Moneda: "PEN", Valor: fmt.Sprintf("%d.%02d", centimos/100, centimos%100)}
}

type codigo struct {
	Lista string `xml:"listID,attr,omitempty"`
	Valor string `xml:",chardata"`
}

type documento struct {
	Esquema string `xml:"schemeID,attr"`
	Valor   string `xml:",chardata"`
}

type cliente struct {
	Documento documento `xml:"cac:PartyIdentification>cbc:ID"`
	Nombre    string    `xml:"cac:PartyLegalEntity>cbc:RegistrationName"`
}

type tributo struct {
	ID     string `xml:"cbc:ID"`
	Nombre string `xml:"cbc:Name"`
	Tipo   string `xml:"cbc:TaxTypeCode"`
}

type categoria struct {
	Exoneracion string  `xml:"cbc:TaxExemptionReasonCode,omitempty"`
	Tributo     tributo `xml:"cac:TaxScheme"`
}

type subtotal struct {
	Base      monto     `xml:"cbc:TaxableAmount"`
	Impuesto  monto     `xml:"cbc:TaxAmount"`
	Categoria categoria `xml:"cac:TaxCategory"`
}

type impuestos struct {
	Impuesto monto    `xml:"cbc:TaxAmount"`
	Subtotal subtotal `xml:"cac:TaxSubtotal"`
}

func sinIGV(centimos int, exoneracion string) impuestos {
	return impuestos{Impuesto: soles(0), Subtotal: subtotal{
		Base: soles(centimos), Impuesto: soles(0),
		Categoria: categoria{Exoneracion: exoneracion, Tributo: tributo{ID: "9997", Nombre: "EXO", Tipo: "VAT"}},
	}}
}

type cantidad struct {
	Unidad string `xml:"unitCode,attr"`
	Valor  int    `xml:",chardata"`
}

type linea struct {
	ID          int       `xml:"cbc:ID"`
	Facturada   *cantidad `xml:"cbc:InvoicedQuantity,omitempty"`
	Acreditada  *cantidad `xml:"cbc:CreditedQuantity,omitempty"`
	Valor       monto     `xml:"cbc:LineExtensionAmount"`
	Impuestos   impuestos `xml:"cac:TaxTotal"`
	Descripcion string    `xml:"cac:Item>cbc:Description"`
	Precio      monto     `xml:"cac:Price>cbc:PriceAmount"`
}

type discrepancia struct {
	Referencia string `xml:"cbc:ReferenceID"`
	Motivo     string `xml:"cbc:ResponseCode"`
	Detalle    string `xml:"cbc:Description"`
}

type referencia struct {
	ID   string `xml:"cbc:ID"`
	Tipo string `xml:"cbc:DocumentTypeCode"`
}

// ubl es la factura, la boleta o la nota de crédito. El emisor lo completa el proveedor con el RUC
// de Puriy, por eso no va aquí.
type ubl struct {
	XMLName       xml.Name
	Espacio       string        `xml:"xmlns,attr"`
	CAC           string        `xml:"xmlns:cac,attr"`
	CBC           string        `xml:"xmlns:cbc,attr"`
	Version       string        `xml:"cbc:UBLVersionID"`
	Adaptacion    string        `xml:"cbc:CustomizationID"`
	ID            string        `xml:"cbc:ID"`
	Fecha         string        `xml:"cbc:IssueDate"`
	Hora          string        `xml:"cbc:IssueTime"`
	Tipo          *codigo       `xml:"cbc:InvoiceTypeCode,omitempty"`
	Moneda        string        `xml:"cbc:DocumentCurrencyCode"`
	Discrepancia  *discrepancia `xml:"cac:DiscrepancyResponse,omitempty"`
	Referencia    *referencia   `xml:"cac:BillingReference>cac:InvoiceDocumentReference,omitempty"`
	Cliente       cliente       `xml:"cac:AccountingCustomerParty>cac:Party"`
	Impuestos     impuestos     `xml:"cac:TaxTotal"`
	Total         monto         `xml:"cac:LegalMonetaryTotal>cbc:PayableAmount"`
	LineasFactura []linea       `xml:"cac:InvoiceLine"`
	LineasNota    []linea       `xml:"cac:CreditNoteLine"`
}

// XML arma el comprobante en UBL 2.1 como lo pide SUNAT. La razón social solo va en la factura: en
// la boleta el nombre es el del pasajero.
func XML(c dominio.Comprobante, razonSocial string) ([]byte, error) {
	fecha := c.Fecha.In(lima)
	documento := ubl{
		XMLName: xml.Name{Local: "Invoice"}, Espacio: espacioFactura, CAC: espacioCAC, CBC: espacioCBC,
		Version: "2.1", Adaptacion: "2.0", ID: c.Codigo(),
		Fecha: fecha.Format(time.DateOnly), Hora: fecha.Format(time.TimeOnly), Moneda: "PEN",
		Cliente:   cliente{Documento: documento{Esquema: c.Cliente.CodigoSUNAT(), Valor: c.Cliente.NumeroDocumento}, Nombre: c.Cliente.Nombre},
		Impuestos: sinIGV(c.TotalCentimos(), ""),
		Total:     soles(c.TotalCentimos()),
	}
	if c.Tipo == dominio.Factura {
		documento.Cliente.Nombre = razonSocial
	}
	lineas := make([]linea, len(c.Items))
	for i, item := range c.Items {
		lineas[i] = linea{ID: i + 1, Valor: soles(item.PrecioCentimos), Impuestos: sinIGV(item.PrecioCentimos, exonerado), Descripcion: item.Descripcion, Precio: soles(item.PrecioCentimos)}
	}
	if c.Tipo == dominio.NotaCredito && c.Anula != nil {
		anulado := fmt.Sprintf("%s-%d", c.Anula.Serie, c.Anula.Numero)
		documento.XMLName.Local, documento.Espacio = "CreditNote", espacioNota
		documento.Discrepancia = &discrepancia{Referencia: anulado, Motivo: motivoAnulacion, Detalle: c.Motivo}
		documento.Referencia = &referencia{ID: anulado, Tipo: codigosTipo[c.Anula.Tipo]}
		for i := range lineas {
			lineas[i].Acreditada = &cantidad{Unidad: "NIU", Valor: 1}
		}
		documento.LineasNota = lineas
	} else {
		documento.Tipo = &codigo{Lista: "0101", Valor: codigosTipo[c.Tipo]}
		for i := range lineas {
			lineas[i].Facturada = &cantidad{Unidad: "NIU", Valor: 1}
		}
		documento.LineasFactura = lineas
	}
	datos, err := xml.MarshalIndent(documento, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("armar el XML de %s: %w", c.Codigo(), err)
	}
	return append([]byte(xml.Header), datos...), nil
}
