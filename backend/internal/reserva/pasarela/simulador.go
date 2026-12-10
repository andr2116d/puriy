// Package pasarela responde los cobros sin mover dinero, según la tarjeta de prueba.
package pasarela

import (
	"context"

	"github.com/andr2116d/puriy/backend/internal/reserva/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

// Simulador reconoce tarjetas de prueba por su token, así ningún número de tarjeta llega a Puriy.
type Simulador struct{}

func (Simulador) Cobrar(_ context.Context, cobro aplicacion.Cobro) (string, error) {
	switch cobro.Token {
	case "tkn_prueba_aprobada":
		return "chr_simulado_" + cobro.Llave, nil
	}
	return "", dominio.PagoRechazado{Motivo: "No reconocemos esa tarjeta"}
}

func (Simulador) Devolver(context.Context, string) error { return nil }
