// Package pasarela responde los cobros sin mover dinero, según la tarjeta de prueba.
package pasarela

import (
	"context"
	"fmt"

	"github.com/andr2116d/puriy/backend/internal/reserva/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

// Simulador reconoce tarjetas de prueba por su token, así ningún número de tarjeta llega a Puriy.
// Como no guarda los cobros, lo que responde al consultar uno se elige al crearlo; el valor cero
// dice que todo cobro consultado se aprobó.
type Simulador struct {
	consulta string
}

// NuevoSimulador recibe lo que responde al consultar un cobro: aprobado, rechazado o sin_cobro.
// Vacío es aprobado.
func NuevoSimulador(consulta string) (Simulador, error) {
	switch consulta {
	case "", "aprobado", "rechazado", "sin_cobro":
		return Simulador{consulta: consulta}, nil
	}
	return Simulador{}, fmt.Errorf("la pasarela simulada no sabe responder %q: debe ser aprobado, rechazado o sin_cobro", consulta)
}

func (Simulador) Cobrar(ctx context.Context, cobro aplicacion.Cobro) (string, error) {
	switch cobro.Token {
	case "tkn_prueba_aprobada":
		return cargoDe(cobro.Llave), nil
	case "tkn_prueba_sin_fondos":
		return "", dominio.PagoRechazado{Motivo: "Fondos insuficientes"}
	case "tkn_prueba_vencida":
		return "", dominio.PagoRechazado{Motivo: "La tarjeta está vencida"}
	case "tkn_prueba_lenta":
		<-ctx.Done()
		return "", ctx.Err()
	}
	return "", dominio.PagoRechazado{Motivo: "No reconocemos esa tarjeta"}
}

func (Simulador) Devolver(context.Context, string) error { return nil }

func (s Simulador) Consultar(_ context.Context, llave string) (dominio.Cargo, bool, error) {
	switch s.consulta {
	case "rechazado":
		return dominio.Cargo{ID: cargoDe(llave), Estado: dominio.CargoRechazado, Motivo: "Fondos insuficientes"}, true, nil
	case "sin_cobro":
		return dominio.Cargo{}, false, nil
	}
	return dominio.Cargo{ID: cargoDe(llave), Estado: dominio.CargoAprobado}, true, nil
}

func cargoDe(llave string) string {
	return "chr_simulado_" + llave
}
