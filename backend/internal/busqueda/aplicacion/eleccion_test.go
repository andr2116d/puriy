package aplicacion_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/andr2116d/puriy/backend/internal/busqueda/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/busqueda/dominio"
)

type pedidoDeDetalle struct {
	salidaID   int64
	sube, baja int
}

type detallesEnMemoria struct {
	detalle dominio.DetalleViaje
	err     error
	pedidos []pedidoDeDetalle
}

func (d *detallesEnMemoria) Detalle(_ context.Context, salidaID int64, sube, baja int) (dominio.DetalleViaje, error) {
	d.pedidos = append(d.pedidos, pedidoDeDetalle{salidaID: salidaID, sube: sube, baja: baja})
	return d.detalle, d.err
}

func detalleDeLas(t *testing.T, hora string) dominio.DetalleViaje {
	t.Helper()
	sube := enLima(t, hora)
	return dominio.DetalleViaje{
		SalidaID:    7,
		Sube:        dominio.Parada{Orden: 2, Ciudad: "Trujillo", Terminal: "Terminal Trujillo", Hora: sube},
		Baja:        dominio.Parada{Orden: 3, Ciudad: "Chiclayo", Terminal: "Terminal Chiclayo", Hora: sube.Add(4 * time.Hour)},
		Comodidades: []string{"wifi", "baño"},
		Servicios:   []dominio.ServicioDelViaje{{TipoAsiento: "Cama 160°", Pisos: []int{1}, PrecioCentimos: 4500, AsientosLibres: 3}},
	}
}

func TestServicios(t *testing.T) {
	t.Run("devuelve los servicios del tramo pedido", func(t *testing.T) {
		detalles := &detallesEnMemoria{detalle: detalleDeLas(t, "2026-12-10 20:00")}

		detalle, err := aplicacion.NuevaEleccion(detalles, relojEn(t, "2026-12-10 10:00")).Servicios(t.Context(), 7, 2, 3)
		if err != nil {
			t.Fatalf("Servicios() = %v", err)
		}
		if diff := cmp.Diff(detalles.detalle, detalle); diff != "" {
			t.Errorf("Servicios() (-quiere +obtenido):\n%s", diff)
		}
		if diff := cmp.Diff([]pedidoDeDetalle{{salidaID: 7, sube: 2, baja: 3}}, detalles.pedidos, cmp.AllowUnexported(pedidoDeDetalle{})); diff != "" {
			t.Errorf("pedidos al repositorio (-quiere +obtenido):\n%s", diff)
		}
	})

	t.Run("rechaza un viaje que sale en 30 minutos o menos", func(t *testing.T) {
		detalles := &detallesEnMemoria{detalle: detalleDeLas(t, "2026-12-10 20:00")}

		_, err := aplicacion.NuevaEleccion(detalles, relojEn(t, "2026-12-10 19:35")).Servicios(t.Context(), 7, 2, 3)
		if !errors.Is(err, dominio.ErrVentaCerrada) {
			t.Errorf("Servicios() a las 19:35 = %v, quiere %v", err, dominio.ErrVentaCerrada)
		}
	})

	t.Run("avisa que el viaje no existe", func(t *testing.T) {
		detalles := &detallesEnMemoria{err: dominio.ErrViajeNoEncontrado}

		_, err := aplicacion.NuevaEleccion(detalles, relojEn(t, "2026-12-10 10:00")).Servicios(t.Context(), 7, 2, 3)
		if !errors.Is(err, dominio.ErrViajeNoEncontrado) {
			t.Errorf("Servicios() = %v, quiere %v", err, dominio.ErrViajeNoEncontrado)
		}
	})

	t.Run("pasa el error de la base", func(t *testing.T) {
		errBase := errors.New("la base no responde")
		detalles := &detallesEnMemoria{err: errBase}

		_, err := aplicacion.NuevaEleccion(detalles, relojEn(t, "2026-12-10 10:00")).Servicios(t.Context(), 7, 2, 3)
		if !errors.Is(err, errBase) {
			t.Errorf("Servicios() = %v, quiere %v", err, errBase)
		}
	})
}
