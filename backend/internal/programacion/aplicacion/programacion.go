// Package aplicacion tiene los casos de uso de la administración de rutas, buses y salidas.
package aplicacion

import (
	"context"
	"fmt"
	"time"

	"github.com/andr2116d/puriy/backend/internal/programacion/dominio"
)

// Base corre una función dentro de una transacción: si la función devuelve un error, nada de lo que
// hizo queda guardado.
type Base interface {
	EnTransaccion(ctx context.Context, hacer func(Transaccion) error) error
}

// Transaccion es lo que un caso de uso puede leer y cambiar dentro de una transacción. Las búsquedas
// fallan con dominio.ErrNoExiste si no encuentran lo pedido.
type Transaccion interface {
	// BloquearSalida lee la salida y la reserva hasta el final de la transacción, así nadie más la
	// cambia mientras tanto.
	BloquearSalida(ctx context.Context, id int64) (Salida, error)
	AsientosVendidos(ctx context.Context, salidaID int64) ([]int, error)
	AsientosDelBus(ctx context.Context, busID int64) ([]int, error)
	CambiarBus(ctx context.Context, salidaID, busID int64) error
	Ruta(ctx context.Context, id int64) (dominio.Ruta, error)
	// CrearSalidas falla con dominio.ErrBusOcupado si una salida se cruza con otra del mismo bus.
	CrearSalidas(ctx context.Context, salidas []NuevaSalida) ([]int64, error)
	RegistrarCambio(ctx context.Context, cambio Cambio) error
}

type Salida struct {
	ID        int64
	RutaID    int64
	BusID     int64
	SaleEn    time.Time
	LlegaEn   time.Time
	Cancelada bool
}

type NuevaSalida struct {
	RutaID  int64
	BusID   int64
	SaleEn  time.Time
	LlegaEn time.Time
	Tarifas []dominio.Tarifa
}

// Programa pide una salida que se repite cada día a la misma hora, con las mismas tarifas.
type Programa struct {
	RutaID        int64
	BusID         int64
	PrimeraSalida time.Time
	Dias          int
	Tarifas       []dominio.Tarifa
}

// Cambio es una fila del registro de quién cambió qué. La fecha la pone la base al guardarlo.
type Cambio struct {
	Entidad   string
	EntidadID int64
	Accion    string
	HechoPor  string
	Detalle   map[string]any
}

type Programacion struct {
	base  Base
	ahora func() time.Time
}

func NuevaProgramacion(base Base, ahora func() time.Time) *Programacion {
	return &Programacion{base: base, ahora: ahora}
}

// CambiarBus pasa la salida a otro bus. Falla con dominio.ErrFaltanAsientosVendidos si al bus nuevo
// le falta un asiento que ya tiene pasajero.
func (p *Programacion) CambiarBus(ctx context.Context, quien string, salidaID, busID int64) error {
	return p.base.EnTransaccion(ctx, func(tx Transaccion) error {
		salida, err := tx.BloquearSalida(ctx, salidaID)
		if err != nil {
			return fmt.Errorf("buscar la salida %d: %w", salidaID, err)
		}
		if salida.Cancelada {
			return fmt.Errorf("cambiar el bus de la salida %d: %w", salidaID, dominio.ErrSalidaCancelada)
		}
		vendidos, err := tx.AsientosVendidos(ctx, salidaID)
		if err != nil {
			return fmt.Errorf("leer los asientos vendidos de la salida %d: %w", salidaID, err)
		}
		asientos, err := tx.AsientosDelBus(ctx, busID)
		if err != nil {
			return fmt.Errorf("leer los asientos del bus %d: %w", busID, err)
		}
		if err := dominio.RevisarCambioDeBus(asientos, vendidos); err != nil {
			return fmt.Errorf("cambiar la salida %d al bus %d: %w", salidaID, busID, err)
		}
		if err := tx.CambiarBus(ctx, salidaID, busID); err != nil {
			return fmt.Errorf("cambiar la salida %d al bus %d: %w", salidaID, busID, err)
		}
		return tx.RegistrarCambio(ctx, Cambio{
			Entidad: "salida", EntidadID: salidaID, Accion: "cambiar_bus", HechoPor: quien,
			Detalle: map[string]any{"busAnterior": salida.BusID, "busNuevo": busID},
		})
	})
}

// ProgramarRepetidas crea todas las salidas del programa en una sola transacción: si una choca con
// otra salida del bus, falla con dominio.ErrBusOcupado y no crea ninguna.
func (p *Programacion) ProgramarRepetidas(ctx context.Context, quien string, programa Programa) ([]int64, error) {
	fechas, err := dominio.SalidasDiarias(programa.PrimeraSalida, programa.Dias, p.ahora())
	if err != nil {
		return nil, err
	}
	if len(programa.Tarifas) == 0 {
		return nil, fmt.Errorf("%w: la salida necesita al menos una tarifa", dominio.ErrTarifaInvalida)
	}
	if _, err := dominio.NuevoTarifario(programa.Tarifas); err != nil {
		return nil, err
	}
	var ids []int64
	err = p.base.EnTransaccion(ctx, func(tx Transaccion) error {
		ruta, err := tx.Ruta(ctx, programa.RutaID)
		if err != nil {
			return fmt.Errorf("buscar la ruta %d: %w", programa.RutaID, err)
		}
		for _, t := range programa.Tarifas {
			if !ruta.TieneTramo(t.Tramo) {
				return fmt.Errorf("%w: %s no tiene el tramo %d-%d", dominio.ErrTarifaInvalida, ruta.Nombre, t.Tramo.Origen, t.Tramo.Destino)
			}
		}
		if _, err := tx.AsientosDelBus(ctx, programa.BusID); err != nil {
			return fmt.Errorf("buscar el bus %d: %w", programa.BusID, err)
		}
		nuevas := make([]NuevaSalida, len(fechas))
		for i, sale := range fechas {
			nuevas[i] = NuevaSalida{RutaID: programa.RutaID, BusID: programa.BusID, SaleEn: sale, LlegaEn: sale.Add(ruta.Duracion()), Tarifas: programa.Tarifas}
		}
		ids, err = tx.CrearSalidas(ctx, nuevas)
		if err != nil {
			return fmt.Errorf("crear %d salidas de la ruta %d: %w", len(nuevas), programa.RutaID, err)
		}
		for i, id := range ids {
			cambio := Cambio{
				Entidad: "salida", EntidadID: id, Accion: "programar", HechoPor: quien,
				Detalle: map[string]any{"rutaId": programa.RutaID, "busId": programa.BusID, "saleEn": nuevas[i].SaleEn},
			}
			if err := tx.RegistrarCambio(ctx, cambio); err != nil {
				return fmt.Errorf("registrar la salida %d: %w", id, err)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return ids, nil
}
