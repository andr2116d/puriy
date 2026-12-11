// Package dominio tiene lo que dice el boleto de un pasajero y cómo va su QR.
package dominio

import (
	"fmt"
	"strings"
	"time"
)

// anticipacion es cuánto antes de la salida hay que presentarse en la terminal.
const anticipacion = 30 * time.Minute

// visibles son los dígitos del documento que se dejan ver en el boleto.
const visibles = 4

// Boleto es lo que se imprime para un pasajero de una venta: su asiento en el tramo que compró.
type Boleto struct {
	VentaID         string
	Codigo          string
	Asiento         int
	Piso            int
	Servicio        string
	Nombres         string
	Apellidos       string
	TipoDocumento   string
	NumeroDocumento string
	Origen          string
	Destino         string
	Terminal        string
	Sale            time.Time
	PrecioCentimos  int64
}

// Identificador es lo único que lleva el QR, además de su firma: la venta y el asiento.
func (b Boleto) Identificador() string {
	return fmt.Sprintf("%s:%d", b.VentaID, b.Asiento)
}

// Clave es la ruta fija del PDF, así un reintento lo reescribe en lugar de duplicarlo.
func (b Boleto) Clave() string {
	return fmt.Sprintf("boletos/%s/%d.pdf", b.VentaID, b.Asiento)
}

func (b Boleto) Presentarse() time.Time {
	return b.Sale.Add(-anticipacion)
}

func (b Boleto) Pasajero() string {
	return b.Nombres + " " + b.Apellidos
}

// DocumentoVisible tapa todo menos los últimos 4 dígitos. Un documento de 4 o menos se tapa entero.
func (b Boleto) DocumentoVisible() string {
	largo := len(b.NumeroDocumento)
	if largo <= visibles {
		return strings.Repeat("*", largo)
	}
	return strings.Repeat("*", largo-visibles) + b.NumeroDocumento[largo-visibles:]
}
