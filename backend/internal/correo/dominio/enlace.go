package dominio

import (
	"fmt"
	"time"

	peru "github.com/andr2116d/puriy/backend/internal/peru/dominio"
)

// Enlace es lo que el correo dice del pago que espera una compra hecha por teléfono.
type Enlace struct {
	Origen        string
	Destino       string
	MontoCentimos int64
	VenceEn       time.Time
	Direccion     string
}

// DelEnlace arma el correo con el que paga quien compró por teléfono.
func DelEnlace(para string, e Enlace) Correo {
	texto := fmt.Sprintf("Tus asientos de %s a %s están apartados.\n\n"+
		"Paga S/ %d.%02d aquí antes de las %s:\n%s\n\n"+
		"Después de esa hora los asientos se liberan. Si no pediste este viaje, ignora este correo.\n",
		e.Origen, e.Destino, e.MontoCentimos/100, e.MontoCentimos%100, e.VenceEn.In(peru.Lima()).Format("15:04"), e.Direccion)
	return Correo{Para: para, Asunto: fmt.Sprintf("Paga tu viaje de %s a %s", e.Origen, e.Destino), Texto: texto}
}
