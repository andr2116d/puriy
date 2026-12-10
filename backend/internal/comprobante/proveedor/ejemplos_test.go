package proveedor_test

import (
	"time"

	"github.com/andr2116d/puriy/backend/internal/comprobante/dominio"
)

func boleta() dominio.Comprobante {
	return dominio.Comprobante{
		ID: "c-1", VentaID: "0190a1b2-0000-7000-8000-000000000001", Tipo: dominio.Boleta, Serie: "B001", Numero: 27,
		Estado: dominio.EnEmision, Fecha: time.Date(2027, 1, 5, 15, 30, 0, 0, time.UTC),
		Cliente: dominio.Cliente{TipoDocumento: "DNI", NumeroDocumento: "45678912", Nombre: "Ana María Quispe Rojas"},
		Items: []dominio.Item{
			{Descripcion: "Pasaje Lima - Trujillo, asiento 12", PrecioCentimos: 4500},
			{Descripcion: "Pasaje Lima - Trujillo, asiento 13", PrecioCentimos: 3805},
		},
	}
}

func factura() dominio.Comprobante {
	c := boleta()
	c.Tipo, c.Serie = dominio.Factura, "F001"
	c.Cliente = dominio.Cliente{TipoDocumento: "RUC", NumeroDocumento: "20123456789"}
	return c
}

func nota() dominio.Comprobante {
	c := boleta()
	c.Tipo, c.Numero, c.Motivo = dominio.NotaCredito, 28, "Anulación de la operación"
	c.Anula = &dominio.Referencia{Tipo: dominio.Boleta, Serie: "B001", Numero: 27}
	return c
}
