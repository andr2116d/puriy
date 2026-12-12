package dominio_test

import (
	"errors"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/andr2116d/puriy/backend/internal/caja/dominio"
)

var ahora = time.Date(2027, 1, 10, 22, 0, 0, 0, time.UTC)

func turno(ventas ...dominio.Venta) dominio.Caja {
	return dominio.Caja{ID: "c-1", Agente: "luis", InicialCentimos: 100_00, Ventas: ventas}
}

func TestCerrar(t *testing.T) {
	ventas := []dominio.Venta{
		{Codigo: "AAAAAA", Canal: dominio.Terminal, Medio: dominio.Efectivo, MontoCentimos: 200_00},
		{Codigo: "BBBBBB", Canal: dominio.Terminal, Medio: dominio.Efectivo, MontoCentimos: 100_00},
		{Codigo: "CCCCCC", Canal: dominio.Terminal, Medio: dominio.Tarjeta, MontoCentimos: 150_00},
	}
	pruebas := []struct {
		nombre     string
		caja       dominio.Caja
		contado    map[dominio.Medio]int64
		cuentas    []dominio.Cuenta
		diferencia int64
	}{
		{
			nombre:  "lo contado cuadra con lo vendido y el monto inicial",
			caja:    turno(ventas...),
			contado: map[dominio.Medio]int64{dominio.Efectivo: 400_00, dominio.Tarjeta: 150_00},
			cuentas: []dominio.Cuenta{
				{Medio: dominio.Efectivo, VendidoCentimos: 300_00, EsperadoCentimos: 400_00, ContadoCentimos: 400_00},
				{Medio: dominio.Tarjeta, VendidoCentimos: 150_00, EsperadoCentimos: 150_00, ContadoCentimos: 150_00},
				{Medio: dominio.Yape},
			},
		},
		{
			nombre:  "falta efectivo",
			caja:    turno(ventas[0]),
			contado: map[dominio.Medio]int64{dominio.Efectivo: 290_00},
			cuentas: []dominio.Cuenta{
				{Medio: dominio.Efectivo, VendidoCentimos: 200_00, EsperadoCentimos: 300_00, ContadoCentimos: 290_00},
				{Medio: dominio.Tarjeta}, {Medio: dominio.Yape},
			},
			diferencia: -10_00,
		},
		{
			nombre: "una venta anulada o pagada en línea no se espera en la caja",
			caja: turno(
				dominio.Venta{Medio: dominio.Efectivo, MontoCentimos: 45_00, Anulada: true},
				dominio.Venta{Canal: dominio.Telefono, Medio: dominio.EnLinea, MontoCentimos: 90_00},
			),
			contado: map[dominio.Medio]int64{dominio.Efectivo: 100_00},
			cuentas: []dominio.Cuenta{
				{Medio: dominio.Efectivo, EsperadoCentimos: 100_00, ContadoCentimos: 100_00},
				{Medio: dominio.Tarjeta}, {Medio: dominio.Yape},
			},
		},
		{
			nombre: "lo devuelto de otro turno sale del efectivo y no es un faltante",
			caja: dominio.Caja{InicialCentimos: 100_00, Ventas: ventas[:1], Devoluciones: []dominio.Devolucion{
				{Codigo: "ZZZZZZ", MontoCentimos: 45_00}, {Codigo: "YYYYYY", MontoCentimos: 5_00},
			}},
			contado: map[dominio.Medio]int64{dominio.Efectivo: 250_00},
			cuentas: []dominio.Cuenta{
				{Medio: dominio.Efectivo, VendidoCentimos: 200_00, DevueltoCentimos: 50_00, EsperadoCentimos: 250_00, ContadoCentimos: 250_00},
				{Medio: dominio.Tarjeta}, {Medio: dominio.Yape},
			},
		},
		{
			nombre: "sin contar nada falta todo",
			caja:   turno(),
			cuentas: []dominio.Cuenta{
				{Medio: dominio.Efectivo, EsperadoCentimos: 100_00},
				{Medio: dominio.Tarjeta}, {Medio: dominio.Yape},
			},
			diferencia: -100_00,
		},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			cierre, err := p.caja.Cerrar(p.contado, ahora)
			if err != nil {
				t.Fatalf("Cerrar() = %v", err)
			}
			if diff := cmp.Diff(p.cuentas, cierre.Cuentas); diff != "" {
				t.Errorf("Cuentas (-quiere +obtenido):\n%s", diff)
			}
			if cierre.Diferencia() != p.diferencia || !cierre.CerradaEn.Equal(ahora) {
				t.Errorf("diferencia = %d en %v, quiere %d", cierre.Diferencia(), cierre.CerradaEn, p.diferencia)
			}
		})
	}

	t.Run("no acepta montos imposibles ni contar lo pagado en línea", func(t *testing.T) {
		for _, contado := range []map[dominio.Medio]int64{
			{dominio.Efectivo: -1}, {dominio.Tarjeta: dominio.MaximoDeCaja + 1}, {dominio.EnLinea: 1}, {"cheque": 1},
		} {
			if _, err := turno().Cerrar(contado, ahora); !errors.Is(err, dominio.ErrMontoInvalido) {
				t.Errorf("Cerrar(%v) = %v, quiere %v", contado, err, dominio.ErrMontoInvalido)
			}
		}
	})
}
