package dominio

import "time"

// VigenciaDelEnlace es cuánto tiene para pagar quien compra por teléfono. Sus asientos siguen
// apartados ese tiempo.
const VigenciaDelEnlace = 15 * time.Minute

// EstadoDeEnlace es en qué va el pago de un enlace.
type EstadoDeEnlace string

const (
	Pendiente  EstadoDeEnlace = "pendiente"
	Pagado     EstadoDeEnlace = "pagado"
	EnRevision EstadoDeEnlace = "en_revision"
	Vencido    EstadoDeEnlace = "vencido"
)

// Enlace es el pago que espera el agente de una venta por teléfono. Codigo es el de la reserva y está
// vacío hasta que se paga. Secreto abre la compra y solo lo tiene un enlace que todavía se puede pagar.
type Enlace struct {
	CompraID      string
	MontoCentimos int64
	VenceEn       time.Time
	Codigo        string
	// CobroSinResolver es verdadero mientras la pasarela no dice si cobró.
	CobroSinResolver bool
	Secreto          string
}

func (e Enlace) Estado(ahora time.Time) EstadoDeEnlace {
	switch {
	case e.Codigo != "":
		return Pagado
	case e.CobroSinResolver:
		return EnRevision
	case e.Secreto == "" || !ahora.Before(e.VenceEn):
		return Vencido
	}
	return Pendiente
}

// Direccion es la página donde se paga la compra. El secreto va después del #, porque el navegador no
// manda esa parte a ningún servidor y así no queda en los registros de nadie.
func Direccion(origenWeb, compraID, secreto string) string {
	return origenWeb + "/pagar/" + compraID + "#" + secreto
}
