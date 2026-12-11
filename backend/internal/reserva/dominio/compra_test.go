package dominio_test

import (
	"errors"
	"testing"
	"time"

	programacion "github.com/andr2116d/puriy/backend/internal/programacion/dominio"
	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

func TestCompraApartar(t *testing.T) {
	ahora := time.Date(2027, 1, 10, 15, 0, 0, 0, time.UTC)
	libre := dominio.AsientoDelBus{Numero: 12}
	preferencial := dominio.AsientoDelBus{Numero: 1, Preferencial: true}
	conAsientos := func(n int) dominio.Compra {
		compra := dominio.NuevaCompra(7, programacion.Tramo{Origen: 1, Destino: 2}, "sub-1", ahora)
		for i := range n {
			compra.Asientos = append(compra.Asientos, dominio.Apartado{Asiento: 20 + i})
		}
		return compra
	}
	pruebas := []struct {
		nombre   string
		compra   dominio.Compra
		asiento  dominio.AsientoDelBus
		necesita bool
		despues  time.Duration
		quiere   error
		yaEstaba bool
	}{
		{nombre: "el primer asiento", compra: conAsientos(0), asiento: libre},
		{nombre: "el quinto asiento", compra: conAsientos(4), asiento: libre},
		{nombre: "un sexto asiento", compra: conAsientos(5), asiento: libre, quiere: dominio.ErrDemasiadosAsientos},
		{nombre: "un asiento que ya es de la compra", compra: conAsientos(5), asiento: dominio.AsientoDelBus{Numero: 20}, yaEstaba: true},
		{nombre: "justo antes de los 10 minutos", compra: conAsientos(1), asiento: libre, despues: 10*time.Minute - time.Second},
		{nombre: "a los 10 minutos", compra: conAsientos(1), asiento: libre, despues: 10 * time.Minute, quiere: dominio.ErrCompraVencida},
		{nombre: "un preferencial sin necesitarlo", compra: conAsientos(0), asiento: preferencial, quiere: dominio.ErrSoloPreferencial},
		{nombre: "un preferencial que se necesita", compra: conAsientos(0), asiento: preferencial, necesita: true},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			yaEstaba, err := p.compra.Revisar(p.asiento, p.necesita, ahora.Add(p.despues))
			if !errors.Is(err, p.quiere) || yaEstaba != p.yaEstaba {
				t.Errorf("Revisar(%+v, %v) = (%v, %v), quiere (%v, %v)", p.asiento, p.necesita, yaEstaba, err, p.yaEstaba, p.quiere)
			}
		})
	}
}

func TestEstadoDe(t *testing.T) {
	pruebas := []struct {
		nombre    string
		vendido   bool
		apartadoA string
		quiere    dominio.Estado
	}{
		{nombre: "sin nadie", quiere: dominio.Libre},
		{nombre: "vendido", vendido: true, quiere: dominio.Vendido},
		{nombre: "apartado por otra compra", apartadoA: "otra", quiere: dominio.Ocupado},
		{nombre: "apartado por esta compra", apartadoA: "mia", quiere: dominio.Tuyo},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			if obtenido := dominio.EstadoDe(p.vendido, p.apartadoA, "mia"); obtenido != p.quiere {
				t.Errorf("EstadoDe(%v, %q) = %q, quiere %q", p.vendido, p.apartadoA, obtenido, p.quiere)
			}
		})
	}
}

func TestCompraVenceAlCobrar(t *testing.T) {
	inicio := time.Date(2027, 1, 10, 15, 0, 0, 0, time.UTC)
	compra := dominio.NuevaCompra(7, programacion.Tramo{Origen: 1, Destino: 2}, "sub-1", inicio)

	pruebas := []struct {
		nombre string
		cobro  time.Time
		quiere time.Time
	}{
		{nombre: "con tiempo de sobra no cambia", cobro: inicio.Add(time.Minute), quiere: compra.VenceEn},
		{nombre: "a segundos de vencer se alarga lo que dura el cobro", cobro: compra.VenceEn.Add(-5 * time.Second), quiere: compra.VenceEn.Add(-5 * time.Second).Add(dominio.TiempoParaCobrar)},
		{nombre: "justo al vencer se alarga desde ese momento", cobro: compra.VenceEn, quiere: compra.VenceEn.Add(dominio.TiempoParaCobrar)},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			if obtenido := compra.VenceAlCobrar(p.cobro); !obtenido.Equal(p.quiere) {
				t.Errorf("VenceAlCobrar(%v) = %v, quiere %v", p.cobro, obtenido, p.quiere)
			}
		})
	}
}
