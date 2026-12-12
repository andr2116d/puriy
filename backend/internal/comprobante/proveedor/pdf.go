package proveedor

import (
	"fmt"

	"github.com/andr2116d/puriy/backend/internal/comprobante/dominio"
	"github.com/andr2116d/puriy/backend/internal/pdf"
	peru "github.com/andr2116d/puriy/backend/internal/peru/dominio"
)

var titulos = map[dominio.Tipo]string{
	dominio.Boleta:      "BOLETA DE VENTA ELECTRÓNICA",
	dominio.Factura:     "FACTURA ELECTRÓNICA",
	dominio.NotaCredito: "NOTA DE CRÉDITO ELECTRÓNICA",
}

// PDF arma la representación impresa en una página A4.
func PDF(c dominio.Comprobante, razonSocial string) []byte {
	nombre := c.Cliente.Nombre
	if c.Tipo == dominio.Factura {
		nombre = razonSocial
	}
	y := 790
	textos := []pdf.Texto{
		{X: 50, Y: y, Negrita: true, Tamano: 16, Valor: titulos[c.Tipo]},
		{X: 50, Y: y - 22, Negrita: true, Tamano: 12, Valor: c.Codigo()},
		{X: 50, Y: y - 50, Tamano: 10, Valor: "Fecha de emisión: " + c.Fecha.In(peru.Lima()).Format("02/01/2006 15:04")},
		{X: 50, Y: y - 66, Tamano: 10, Valor: "Cliente: " + c.Cliente.TipoDocumento + " " + c.Cliente.NumeroDocumento},
		{X: 50, Y: y - 82, Tamano: 10, Valor: nombre},
	}
	y -= 110
	if c.Anula != nil {
		textos = append(textos, pdf.Texto{X: 50, Y: y, Tamano: 10, Valor: fmt.Sprintf("Anula %s-%d: %s", c.Anula.Serie, c.Anula.Numero, c.Motivo)})
		y -= 24
	}
	for _, item := range c.Items {
		textos = append(textos, pdf.Texto{X: 50, Y: y, Tamano: 10, Valor: item.Descripcion}, pdf.Texto{X: 460, Y: y, Tamano: 10, Valor: "S/ " + soles(item.PrecioCentimos).Valor})
		y -= 16
	}
	textos = append(textos,
		pdf.Texto{X: 50, Y: y - 12, Negrita: true, Tamano: 11, Valor: "Total: S/ " + soles(c.TotalCentimos()).Valor},
		pdf.Texto{X: 50, Y: y - 30, Tamano: 9, Valor: "Operación exonerada del IGV"},
		pdf.Texto{X: 50, Y: y - 44, Tamano: 9, Valor: "Reemplaza al boleto de viaje en papel."},
	)
	return pdf.Escribir(pdf.Pagina{Textos: textos})
}
