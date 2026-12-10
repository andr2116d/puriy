package dominio

import (
	"fmt"
	"time"
)

// Estado dice si el comprobante ya fue aceptado. En emisión tiene su número reservado, aunque el
// proveedor todavía no lo haya recibido.
type Estado string

const (
	EnEmision Estado = "en_emision"
	Emitido   Estado = "emitido"
)

// Item es una línea del comprobante: un asiento vendido.
type Item struct {
	Descripcion    string
	PrecioCentimos int
}

// Referencia es el comprobante que anula una nota de crédito.
type Referencia struct {
	Tipo   Tipo
	Serie  string
	Numero int
}

type Comprobante struct {
	ID      string
	VentaID string
	Tipo    Tipo
	Serie   string
	Numero  int
	Estado  Estado
	Fecha   time.Time
	Cliente Cliente
	Items   []Item
	Anula   *Referencia
	Motivo  string
}

func (c Comprobante) Codigo() string { return fmt.Sprintf("%s-%d", c.Serie, c.Numero) }

// TotalCentimos suma las líneas tal cual: el transporte terrestre de pasajeros está exonerado de
// IGV.
func (c Comprobante) TotalCentimos() int {
	total := 0
	for _, item := range c.Items {
		total += item.PrecioCentimos
	}
	return total
}

// Claves son los lugares de S3 donde quedan los archivos del comprobante.
type Claves struct {
	PDF        string
	XML        string
	Constancia string
}

// Claves pone los tres archivos bajo la venta, así todo lo de una venta se encuentra junto.
func (c Comprobante) Claves() Claves {
	base := fmt.Sprintf("ventas/%s/%s", c.VentaID, c.Codigo())
	return Claves{PDF: base + ".pdf", XML: base + ".xml", Constancia: base + "-constancia.xml"}
}

// Archivos son lo que devuelve el proveedor: la representación impresa, el XML firmado y la
// constancia de recepción de SUNAT.
type Archivos struct {
	PDF        []byte
	XML        []byte
	Constancia []byte
}
