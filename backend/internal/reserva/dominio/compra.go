// Package dominio tiene las reglas para apartar asientos mientras se paga una compra.
package dominio

import (
	"errors"
	"slices"
	"time"

	programacion "github.com/andr2116d/puriy/backend/internal/programacion/dominio"
)

const (
	MaximoAsientos = 5
	// DuracionDelApartado se cuenta desde el primer asiento y vale para toda la compra, así agregar
	// asientos no alarga la espera de los demás pasajeros.
	DuracionDelApartado = 10 * time.Minute
	// MaximoComprasEnCurso evita que una persona acapare un bus.
	MaximoComprasEnCurso = 2
)

var (
	ErrAsientoOcupado     = errors.New("el asiento ya está ocupado en el tramo")
	ErrAsientoNoExiste    = errors.New("el bus no tiene ese asiento a la venta en el tramo")
	ErrDemasiadosAsientos = errors.New("la compra ya tiene el máximo de asientos")
	ErrDemasiadasCompras  = errors.New("hay demasiadas compras con asientos apartados")
	ErrCompraNoExiste     = errors.New("la compra no existe")
	ErrCompraVencida      = errors.New("los apartados de la compra vencieron")
	ErrSoloPreferencial   = errors.New("el asiento es preferencial")
	ErrViajeNoDisponible  = errors.New("el viaje no está a la venta")
	ErrCompraDeOtroViaje  = errors.New("la compra es de otra salida o tramo")
)

// AsientoDelBus es un asiento tal como lo fija el bus.
type AsientoDelBus struct {
	Numero       int
	Preferencial bool
}

// Apartado es un asiento que la compra tiene guardado.
type Apartado struct {
	Asiento              int
	NecesitaPreferencial bool
}

// Compra junta los asientos apartados de un tramo de una salida. Titular identifica a quien compra:
// su cuenta o, sin cuenta, su navegador.
type Compra struct {
	ID       string
	SalidaID int64
	Tramo    programacion.Tramo
	Titular  string
	VenceEn  time.Time
	Asientos []Apartado
}

// PrefijoNavegador marca a quien compra sin cuenta, para que al crear una sus ventas pasen a ella.
const PrefijoNavegador = "navegador:"

// PrefijoMostrador marca las ventas que cobró un agente: son de su cliente, así que no aparecen entre
// los viajes del agente y pasan a la cuenta del cliente cuando la crea.
const PrefijoMostrador = "mostrador:"

func TitularDeMostrador(agenteID string) string { return PrefijoMostrador + agenteID }

func TitularDeCuenta(usuarioID string) string { return "cuenta:" + usuarioID }

func TitularDeNavegador(sesion string) string { return PrefijoNavegador + sesion }

func NuevaCompra(salidaID int64, tramo programacion.Tramo, titular string, ahora time.Time) Compra {
	return Compra{SalidaID: salidaID, Tramo: tramo, Titular: titular, VenceEn: ahora.Add(DuracionDelApartado)}
}

// VenceAlCobrar es el nuevo vencimiento de la compra cuando su cobro empieza en ahora. Si faltan
// segundos para vencer, se alarga lo que dura el cobro, porque si no el trabajador soltaría los
// asientos mientras se cobran y otra persona podría tomarlos, y habría que devolver el dinero.
func (c Compra) VenceAlCobrar(ahora time.Time) time.Time {
	if cobrando := ahora.Add(TiempoParaCobrar); cobrando.After(c.VenceEn) {
		return cobrando
	}
	return c.VenceEn
}

func (c Compra) Vigente(ahora time.Time) bool {
	return ahora.Before(c.VenceEn)
}

// Revisar dice si la compra puede apartar el asiento. yaEstaba es verdadero si la compra ya lo
// tiene, así repetir el pedido no cambia nada.
func (c Compra) Revisar(asiento AsientoDelBus, necesitaPreferencial bool, ahora time.Time) (yaEstaba bool, err error) {
	switch {
	case !c.Vigente(ahora):
		return false, ErrCompraVencida
	case slices.ContainsFunc(c.Asientos, func(a Apartado) bool { return a.Asiento == asiento.Numero }):
		return true, nil
	case len(c.Asientos) >= MaximoAsientos:
		return false, ErrDemasiadosAsientos
	case asiento.Preferencial && !necesitaPreferencial:
		return false, ErrSoloPreferencial
	}
	return false, nil
}
