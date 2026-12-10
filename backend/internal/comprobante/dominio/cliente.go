// Package dominio decide a quién va el comprobante electrónico de una venta y cómo se nombra.
package dominio

import "strings"

type Tipo string

const (
	Boleta      Tipo = "boleta"
	Factura     Tipo = "factura"
	NotaCredito Tipo = "nota_credito"
)

// Pasajero son los datos del pasajero que la venta guarda cifrados.
type Pasajero struct {
	TipoDocumento   string
	NumeroDocumento string
	Nombres         string
	Apellidos       string
}

// Cliente es a quién va el comprobante. La factura lleva solo el RUC: la razón social la consulta
// el proveedor en SUNAT.
type Cliente struct {
	TipoDocumento   string
	NumeroDocumento string
	Nombre          string
}

// codigosSUNAT son los tipos de documento de identidad del catálogo 6 de SUNAT.
var codigosSUNAT = map[string]string{"DNI": "1", "CE": "4", "RUC": "6", "PAS": "7"}

func (c Cliente) CodigoSUNAT() string { return codigosSUNAT[c.TipoDocumento] }

// Elegir da factura si quien compra escribió un RUC y, si no, boleta a nombre del primer pasajero,
// porque la compra no pide el documento de quien paga.
func Elegir(ruc string, primero Pasajero) (Tipo, Cliente) {
	if ruc != "" {
		return Factura, Cliente{TipoDocumento: "RUC", NumeroDocumento: ruc}
	}
	return Boleta, Cliente{
		TipoDocumento:   primero.TipoDocumento,
		NumeroDocumento: primero.NumeroDocumento,
		Nombre:          strings.TrimSpace(primero.Nombres + " " + primero.Apellidos),
	}
}

// SerieDe da la serie de la boleta o de la factura. La nota de crédito usa la del comprobante que
// anula.
func SerieDe(tipo Tipo) string {
	if tipo == Factura {
		return "F001"
	}
	return "B001"
}
