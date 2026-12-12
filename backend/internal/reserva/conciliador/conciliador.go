// Package conciliador arma la conciliación de pagos para las dos Lambdas que la usan: la que atiende
// los avisos de la pasarela y la que concilia cada 5 minutos.
package conciliador

import (
	"context"
	"time"

	"github.com/andr2116d/puriy/backend/internal/basedatos"
	"github.com/andr2116d/puriy/backend/internal/reserva/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/reserva/pasarela"
	"github.com/andr2116d/puriy/backend/internal/reserva/postgres"
)

type configuracion struct {
	base      basedatos.Configuracion
	simulador pasarela.Simulador
}

// leerConfiguracion lee la base de BASE_DATOS_*, que en AWS apunta al RDS Proxy, y de
// PASARELA_CONSULTA lo que responde la pasarela simulada al consultar un cobro.
func leerConfiguracion(variable func(string) string) (configuracion, error) {
	base, err := basedatos.LeerConfiguracion(variable)
	if err != nil {
		return configuracion{}, err
	}
	simulador, err := pasarela.NuevoSimulador(variable("PASARELA_CONSULTA"))
	if err != nil {
		return configuracion{}, err
	}
	return configuracion{base: base, simulador: simulador}, nil
}

// Armar conecta la base una sola vez, antes de la primera invocación: el pool se reutiliza entre
// invocaciones.
func Armar(ctx context.Context, variable func(string) string) (*aplicacion.Conciliacion, error) {
	config, err := leerConfiguracion(variable)
	if err != nil {
		return nil, err
	}
	pool, err := basedatos.ConectarComoTarea(ctx, config.base)
	if err != nil {
		return nil, err
	}
	repositorio := postgres.NuevoRepositorio(pool)
	return aplicacion.NuevaConciliacion(repositorio, repositorio, config.simulador, time.Now), nil
}
