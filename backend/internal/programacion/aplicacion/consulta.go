package aplicacion

import (
	"context"
	"fmt"
	"time"

	"github.com/andr2116d/puriy/backend/internal/programacion/dominio"
)

// SalidasPorPagina es el máximo que devuelve una consulta de salidas.
const SalidasPorPagina = 50

// Consultas lee sin cambiar nada. Tarifas falla con dominio.ErrNoExiste si la salida no existe.
type Consultas interface {
	Tarifas(ctx context.Context, salidaID int64) ([]dominio.Tarifa, error)
	Salidas(ctx context.Context, limite int) ([]ResumenSalida, error)
}

// ResumenSalida es lo que la administración ve de cada salida en la lista.
type ResumenSalida struct {
	ID        int64
	Ruta      string
	Placa     string
	SaleEn    time.Time
	LlegaEn   time.Time
	Cancelada bool
	Vendidos  int
}

type Consulta struct {
	consultas Consultas
}

func NuevaConsulta(consultas Consultas) *Consulta {
	return &Consulta{consultas: consultas}
}

// PrecioDeTramo devuelve lo que cuesta el tramo de la salida en ese tipo de asiento, con la tarifa
// del propio tramo.
func (c *Consulta) PrecioDeTramo(ctx context.Context, salidaID int64, tramo dominio.Tramo, tipoAsiento string) (int64, error) {
	tarifas, err := c.consultas.Tarifas(ctx, salidaID)
	if err != nil {
		return 0, fmt.Errorf("leer las tarifas de la salida %d: %w", salidaID, err)
	}
	tarifario, err := dominio.NuevoTarifario(tarifas)
	if err != nil {
		return 0, fmt.Errorf("leer las tarifas de la salida %d: %w", salidaID, err)
	}
	return tarifario.Precio(tramo, tipoAsiento)
}

// Salidas devuelve las próximas salidas, hasta 50 por consulta.
func (c *Consulta) Salidas(ctx context.Context, limite int) ([]ResumenSalida, error) {
	if limite <= 0 || limite > SalidasPorPagina {
		limite = SalidasPorPagina
	}
	salidas, err := c.consultas.Salidas(ctx, limite)
	if err != nil {
		return nil, fmt.Errorf("leer las salidas: %w", err)
	}
	return salidas, nil
}
