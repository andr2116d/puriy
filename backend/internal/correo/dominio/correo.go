// Package dominio arma el correo que recibe quien compra: sus boletos, su comprobante y el resumen
// del viaje.
package dominio

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	boleto "github.com/andr2116d/puriy/backend/internal/boleto/dominio"
	peru "github.com/andr2116d/puriy/backend/internal/peru/dominio"
)

// Adjunto es un archivo que viaja con el correo.
type Adjunto struct {
	Nombre    string
	Tipo      string
	Contenido []byte
}

// Correo es un mensaje listo para mandar a una sola persona.
type Correo struct {
	Para     string
	Asunto   string
	Texto    string
	Adjuntos []Adjunto
}

// Comprobante es lo que el correo dice del comprobante de la venta: si es boleta o factura, y su
// serie y número.
type Comprobante struct {
	Tipo   string
	Codigo string
}

func NombreDelBoleto(asiento int) string {
	return fmt.Sprintf("boleto-asiento-%d.pdf", asiento)
}

func NombreDelComprobante(c Comprobante) string {
	return fmt.Sprintf("%s-%s.pdf", c.Tipo, c.Codigo)
}

// DeLaVenta arma el correo con los boletos de una venta, que son todos del mismo viaje. El
// documento de cada pasajero va tapado menos sus últimos 4 dígitos, como en el boleto. boletos no
// puede venir vacío.
func DeLaVenta(para string, boletos []boleto.Boleto, comprobante Comprobante, adjuntos []Adjunto) Correo {
	ordenados := slices.SortedFunc(slices.Values(boletos), func(a, b boleto.Boleto) int { return cmp.Compare(a.Asiento, b.Asiento) })
	viaje := ordenados[0]
	sale := viaje.Sale.In(peru.Lima())

	var texto strings.Builder
	fmt.Fprintf(&texto, "Tu compra está confirmada. Van adjuntos el boleto de cada pasajero y tu %s %s.\n\n", comprobante.Tipo, comprobante.Codigo)
	fmt.Fprintf(&texto, "Reserva: %s\n", viaje.Codigo)
	fmt.Fprintf(&texto, "Viaje: %s a %s\n", viaje.Origen, viaje.Destino)
	fmt.Fprintf(&texto, "Sale el %s a las %s, desde %s.\n", sale.Format("02/01/2006"), sale.Format("15:04"), viaje.Terminal)
	fmt.Fprintf(&texto, "Hay que estar en la terminal a las %s.\n\n", viaje.Presentarse().In(peru.Lima()).Format("15:04"))
	texto.WriteString("Pasajeros:\n")
	for _, b := range ordenados {
		fmt.Fprintf(&texto, "- Asiento %d: %s, %s %s\n", b.Asiento, b.Pasajero(), b.TipoDocumento, b.DocumentoVisible())
	}
	texto.WriteString("\nAl subir al bus se muestra el QR de cada boleto, en el celular o impreso.\n")

	return Correo{
		Para:     para,
		Asunto:   fmt.Sprintf("Tus boletos de Puriy: %s a %s, reserva %s", viaje.Origen, viaje.Destino, viaje.Codigo),
		Texto:    texto.String(),
		Adjuntos: slices.Clone(adjuntos),
	}
}
