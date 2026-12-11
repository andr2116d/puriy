package pasarela_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/andr2116d/puriy/backend/internal/reserva/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
	"github.com/andr2116d/puriy/backend/internal/reserva/pasarela"
)

var (
	_ aplicacion.Pasarela         = pasarela.Simulador{}
	_ aplicacion.ConsultaDeCobros = pasarela.Simulador{}
)

func TestSimuladorCobrar(t *testing.T) {
	pruebas := []struct {
		token  string
		motivo string
	}{
		{token: "tkn_prueba_aprobada"},
		{token: "tkn_prueba_sin_fondos", motivo: "Fondos insuficientes"},
		{token: "tkn_prueba_vencida", motivo: "La tarjeta está vencida"},
		{token: "tkn_inventado", motivo: "No reconocemos esa tarjeta"},
	}
	for _, p := range pruebas {
		t.Run(p.token, func(t *testing.T) {
			cargo, err := pasarela.Simulador{}.Cobrar(t.Context(), aplicacion.Cobro{Token: p.token, MontoCentimos: 4500, Llave: "pago-1"})

			var rechazo dominio.PagoRechazado
			if p.motivo == "" {
				if err != nil || cargo != "chr_simulado_pago-1" {
					t.Errorf("Cobrar() = (%q, %v), quiere el cargo del pago", cargo, err)
				}
				return
			}
			if !errors.As(err, &rechazo) || rechazo.Motivo != p.motivo {
				t.Errorf("Cobrar() = %v, quiere el rechazo %q", err, p.motivo)
			}
		})
	}

	t.Run("una pasarela lenta no responde antes del plazo", func(t *testing.T) {
		ctx, cancelar := context.WithTimeout(t.Context(), 10*time.Millisecond)
		defer cancelar()

		_, err := pasarela.Simulador{}.Cobrar(ctx, aplicacion.Cobro{Token: "tkn_prueba_lenta"})

		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("Cobrar() = %v, quiere que venza el plazo", err)
		}
	})
}

func TestSimuladorConsultar(t *testing.T) {
	pruebas := []struct {
		respuesta string
		quiere    dominio.Cargo
		existe    bool
	}{
		{respuesta: "", quiere: dominio.Cargo{ID: "chr_simulado_pago-1", Estado: dominio.CargoAprobado}, existe: true},
		{respuesta: "aprobado", quiere: dominio.Cargo{ID: "chr_simulado_pago-1", Estado: dominio.CargoAprobado}, existe: true},
		{respuesta: "rechazado", quiere: dominio.Cargo{ID: "chr_simulado_pago-1", Estado: dominio.CargoRechazado, Motivo: "Fondos insuficientes"}, existe: true},
		{respuesta: "sin_cobro"},
	}
	for _, p := range pruebas {
		t.Run("responde "+p.respuesta, func(t *testing.T) {
			simulador, err := pasarela.NuevoSimulador(p.respuesta)
			if err != nil {
				t.Fatalf("NuevoSimulador(%q) = %v", p.respuesta, err)
			}

			cargo, existe, err := simulador.Consultar(t.Context(), "pago-1")

			if err != nil || existe != p.existe || cargo != p.quiere {
				t.Errorf("Consultar() = (%+v, %v, %v), quiere (%+v, %v, nil)", cargo, existe, err, p.quiere, p.existe)
			}
		})
	}

	t.Run("rechaza una respuesta que no conoce", func(t *testing.T) {
		if _, err := pasarela.NuevoSimulador("tal_vez"); err == nil {
			t.Error("NuevoSimulador(tal_vez) = nil, quiere un error")
		}
	})
}
