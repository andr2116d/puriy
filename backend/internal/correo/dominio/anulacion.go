package dominio

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	caja "github.com/andr2116d/puriy/backend/internal/caja/dominio"
	peru "github.com/andr2116d/puriy/backend/internal/peru/dominio"
)

// Anulacion es lo que el correo dice de una venta anulada: qué viaje era y qué pasa con el dinero.
type Anulacion struct {
	Codigo        string
	Origen        string
	Destino       string
	Sale          time.Time
	Asientos      []int
	MontoCentimos int64
	Medio         caja.Medio
	// Devuelto es si la pasarela ya devolvió lo que cobró.
	Devuelto bool
	// Terminal es donde se devuelve lo que se cobró en una terminal.
	Terminal string
}

// devolucion explica por dónde vuelve el dinero. No promete días, porque eso lo decide el banco.
func (a Anulacion) devolucion() string {
	monto := fmt.Sprintf("S/ %d.%02d", a.MontoCentimos/100, a.MontoCentimos%100)
	switch {
	case a.Medio == caja.Efectivo:
		return fmt.Sprintf("La devolución de %s es en efectivo, en la caja de %s.", monto, a.Terminal)
	case a.Medio == caja.Tarjeta:
		return fmt.Sprintf("La devolución de %s vuelve a la tarjeta con la que se pagó, desde el POS de %s.", monto, a.Terminal)
	case a.Medio == caja.Yape:
		return fmt.Sprintf("La devolución de %s es por Yape, desde %s.", monto, a.Terminal)
	case a.Devuelto:
		return fmt.Sprintf("Devolvimos %s al medio con el que se pagó. El banco decide cuántos días tarda en mostrarlo.", monto)
	}
	return fmt.Sprintf("La devolución de %s está en proceso y vuelve al medio con el que se pagó.", monto)
}

// DeLaAnulacion arma el correo que avisa una venta anulada. El motivo no va: lo escribe el supervisor
// para el registro y puede hablar de otras personas.
func DeLaAnulacion(para string, a Anulacion, adjuntos []Adjunto) Correo {
	asientos := make([]string, len(a.Asientos))
	for i, numero := range a.Asientos {
		asientos[i] = strconv.Itoa(numero)
	}
	nombre := "Asiento"
	if len(asientos) > 1 {
		nombre = "Asientos"
	}
	sale := a.Sale.In(peru.Lima())
	texto := fmt.Sprintf("Tu compra se anuló y sus boletos ya no sirven para viajar.\n\n"+
		"Reserva: %s\nViaje: %s a %s, el %s a las %s\n%s: %s\n\n%s\n\nVa adjunta la nota de crédito.\n",
		a.Codigo, a.Origen, a.Destino, sale.Format("02/01/2006"), sale.Format("15:04"), nombre, strings.Join(asientos, ", "), a.devolucion())
	return Correo{
		Para:     para,
		Asunto:   fmt.Sprintf("Anulamos tu viaje de %s a %s, reserva %s", a.Origen, a.Destino, a.Codigo),
		Texto:    texto,
		Adjuntos: adjuntos,
	}
}
