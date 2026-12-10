package proveedor_test

import (
	"encoding/xml"
	"strings"
	"testing"

	"github.com/andr2116d/puriy/backend/internal/comprobante/proveedor"
)

func TestXML(t *testing.T) {
	casos := []struct {
		nombre string
		xml    func() ([]byte, error)
		quiere []string
	}{
		{"la boleta va con el documento del pasajero", func() ([]byte, error) { return proveedor.XML(boleta(), "") }, []string{
			"<Invoice ", "<cbc:ID>B001-27</cbc:ID>", "<cbc:IssueDate>2027-01-05</cbc:IssueDate>", "<cbc:IssueTime>10:30:00</cbc:IssueTime>",
			`<cbc:InvoiceTypeCode listID="0101">03</cbc:InvoiceTypeCode>`, "<cbc:DocumentCurrencyCode>PEN</cbc:DocumentCurrencyCode>",
			`<cbc:ID schemeID="1">45678912</cbc:ID>`, "<cbc:RegistrationName>Ana María Quispe Rojas</cbc:RegistrationName>",
			`<cbc:PayableAmount currencyID="PEN">83.05</cbc:PayableAmount>`, `<cbc:LineExtensionAmount currencyID="PEN">45.00</cbc:LineExtensionAmount>`,
			"<cbc:Description>Pasaje Lima - Trujillo, asiento 12</cbc:Description>",
			"<cbc:TaxExemptionReasonCode>20</cbc:TaxExemptionReasonCode>", "<cbc:ID>9997</cbc:ID>", "<cbc:Name>EXO</cbc:Name>",
		}},
		{"la factura va con el RUC y la razón social", func() ([]byte, error) { return proveedor.XML(factura(), "Empresa de Prueba S.A.C.") }, []string{
			`<cbc:InvoiceTypeCode listID="0101">01</cbc:InvoiceTypeCode>`, `<cbc:ID schemeID="6">20123456789</cbc:ID>`,
			"<cbc:RegistrationName>Empresa de Prueba S.A.C.</cbc:RegistrationName>",
		}},
		{"la nota de crédito nombra lo que anula y por qué", func() ([]byte, error) { return proveedor.XML(nota(), "") }, []string{
			"<CreditNote ", "<cbc:ID>B001-28</cbc:ID>", "<cbc:ReferenceID>B001-27</cbc:ReferenceID>", "<cbc:ResponseCode>01</cbc:ResponseCode>",
			"<cbc:Description>Anulación de la operación</cbc:Description>", "<cbc:DocumentTypeCode>03</cbc:DocumentTypeCode>",
		}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			datos, err := c.xml()
			if err != nil {
				t.Fatalf("XML() = %v", err)
			}
			if err := xml.Unmarshal(datos, new(struct{})); err != nil {
				t.Errorf("el XML no se lee: %v", err)
			}
			for _, parte := range c.quiere {
				if !strings.Contains(string(datos), parte) {
					t.Errorf("falta %s en:\n%s", parte, datos)
				}
			}
		})
	}
}
