package aplicacion

import (
	"context"
	"errors"
	"fmt"
	"time"

	manifiesto "github.com/andr2116d/puriy/backend/internal/manifiesto/dominio"
)

// porVuelta limita cuántas salidas se cierran y cuántos manifiestos se guardan en una invocación, así
// la función termina a tiempo aunque se junten muchas; las demás quedan para la siguiente vuelta.
const porVuelta = 20

// Cierres es lo que la base sabe de los cierres del embarque.
type Cierres interface {
	// SalidasPorCerrar devuelve las salidas sin cerrar cuyo bus pasó por la última parada donde se
	// sube hasta ese momento.
	SalidasPorCerrar(ctx context.Context, hasta time.Time, limite int) ([]int64, error)
	// CerrarEmbarque no falla si la salida ya estaba cerrada.
	CerrarEmbarque(ctx context.Context, salidaID int64, ahora time.Time) error
	// ManifiestosPendientes devuelve las salidas cerradas cuyo manifiesto todavía no se guardó.
	ManifiestosPendientes(ctx context.Context, limite int) ([]int64, error)
	ManifiestoGuardado(ctx context.Context, salidaID int64, ahora time.Time) error
}

// Impresor guarda el manifiesto de una salida; lo cumple el Generador.
type Impresor interface {
	Generar(ctx context.Context, salidaID int64) error
}

// Cierre cierra el embarque de las salidas que ya pasaron y guarda el manifiesto de cada una.
type Cierre struct {
	cierres  Cierres
	impresor Impresor
	ahora    func() time.Time
}

func NuevoCierre(cierres Cierres, impresor Impresor, ahora func() time.Time) *Cierre {
	return &Cierre{cierres: cierres, impresor: impresor, ahora: ahora}
}

// CerrarVencidos primero cierra y después imprime: un manifiesto se arma con la salida ya cerrada,
// así nadie sube después. Una salida que falla no detiene a las demás; su error vuelve para la
// alarma de la función y la siguiente vuelta la intenta otra vez.
func (c *Cierre) CerrarVencidos(ctx context.Context) error {
	ahora := c.ahora()
	var fallos []error
	salidas, err := c.cierres.SalidasPorCerrar(ctx, ahora.Add(-manifiesto.EsperaParaCerrar), porVuelta)
	if err != nil {
		fallos = append(fallos, fmt.Errorf("leer las salidas por cerrar: %w", err))
	}
	for _, salida := range salidas {
		if err := c.cierres.CerrarEmbarque(ctx, salida, ahora); err != nil {
			fallos = append(fallos, err)
		}
	}
	pendientes, err := c.cierres.ManifiestosPendientes(ctx, porVuelta)
	if err != nil {
		return errors.Join(append(fallos, fmt.Errorf("leer los manifiestos pendientes: %w", err))...)
	}
	for _, salida := range pendientes {
		if err := c.guardar(ctx, salida); err != nil {
			fallos = append(fallos, err)
		}
	}
	return errors.Join(fallos...)
}

func (c *Cierre) guardar(ctx context.Context, salida int64) error {
	if err := c.impresor.Generar(ctx, salida); err != nil {
		return err
	}
	return c.cierres.ManifiestoGuardado(ctx, salida, c.ahora())
}
