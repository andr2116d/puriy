package proveedor

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/andr2116d/puriy/backend/internal/comprobante/dominio"
)

var titulos = map[dominio.Tipo]string{
	dominio.Boleta:      "BOLETA DE VENTA ELECTRÓNICA",
	dominio.Factura:     "FACTURA ELECTRÓNICA",
	dominio.NotaCredito: "NOTA DE CRÉDITO ELECTRÓNICA",
}

// texto es una línea de la página: dónde va, con qué letra y qué dice.
type texto struct {
	x, y    int
	negrita bool
	tamano  int
	valor   string
}

// PDF arma la representación impresa en una página A4. Usa las letras que todo visor trae, así el
// archivo no lleva fuentes y pesa poco.
func PDF(c dominio.Comprobante, razonSocial string) []byte {
	nombre := c.Cliente.Nombre
	if c.Tipo == dominio.Factura {
		nombre = razonSocial
	}
	y := 790
	textos := []texto{
		{50, y, true, 16, titulos[c.Tipo]},
		{50, y - 22, true, 12, c.Codigo()},
		{50, y - 50, false, 10, "Fecha de emisión: " + c.Fecha.In(lima).Format("02/01/2006 15:04")},
		{50, y - 66, false, 10, "Cliente: " + c.Cliente.TipoDocumento + " " + c.Cliente.NumeroDocumento},
		{50, y - 82, false, 10, nombre},
	}
	y -= 110
	if c.Anula != nil {
		textos = append(textos, texto{50, y, false, 10, fmt.Sprintf("Anula %s-%d: %s", c.Anula.Serie, c.Anula.Numero, c.Motivo)})
		y -= 24
	}
	for _, item := range c.Items {
		textos = append(textos, texto{50, y, false, 10, item.Descripcion}, texto{460, y, false, 10, "S/ " + soles(item.PrecioCentimos).Valor})
		y -= 16
	}
	textos = append(textos,
		texto{50, y - 12, true, 11, "Total: S/ " + soles(c.TotalCentimos()).Valor},
		texto{50, y - 30, false, 9, "Operación exonerada del IGV"},
		texto{50, y - 44, false, 9, "Reemplaza al boleto de viaje en papel."},
	)
	return pagina(textos)
}

func pagina(textos []texto) []byte {
	var contenido bytes.Buffer
	for _, t := range textos {
		letra := "F1"
		if t.negrita {
			letra = "F2"
		}
		fmt.Fprintf(&contenido, "BT /%s %d Tf %d %d Td (%s) Tj ET\n", letra, t.tamano, t.x, t.y, cadena(t.valor))
	}
	objetos := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Resources << /Font << /F1 4 0 R /F2 5 0 R >> >> /Contents 6 0 R >>",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica-Bold /Encoding /WinAnsiEncoding >>",
		fmt.Sprintf("<< /Length %d >>\nstream\n%sendstream", contenido.Len(), contenido.String()),
	}
	var pdf bytes.Buffer
	pdf.WriteString("%PDF-1.4\n")
	posiciones := make([]int, len(objetos))
	for i, objeto := range objetos {
		posiciones[i] = pdf.Len()
		fmt.Fprintf(&pdf, "%d 0 obj\n%s\nendobj\n", i+1, objeto)
	}
	indice := pdf.Len()
	fmt.Fprintf(&pdf, "xref\n0 %d\n0000000000 65535 f \n", len(objetos)+1)
	for _, posicion := range posiciones {
		fmt.Fprintf(&pdf, "%010d 00000 n \n", posicion)
	}
	fmt.Fprintf(&pdf, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objetos)+1, indice)
	return pdf.Bytes()
}

// cadena pasa el texto a WinAnsi, que trae las tildes y la eñe en los mismos códigos que Latin-1,
// y escapa lo que PDF lee como fin de cadena.
func cadena(valor string) string {
	var salida strings.Builder
	for _, letra := range valor {
		switch {
		case letra == '(' || letra == ')' || letra == '\\':
			salida.WriteByte('\\')
			salida.WriteByte(byte(letra))
		case letra < 0x20 || (letra >= 0x7f && letra < 0xa0) || letra > 0xff:
			salida.WriteByte('?')
		default:
			salida.WriteByte(byte(letra))
		}
	}
	return salida.String()
}
