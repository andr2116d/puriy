package aplicacion_test

import (
	"context"
	"errors"
	"testing"

	"github.com/andr2116d/puriy/backend/internal/reserva/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

type ventasEnMemoria struct {
	compras map[string]dominio.CompraHecha
	pedidas int
	err     error
}

func (v *ventasEnMemoria) CompraHecha(_ context.Context, codigo string, huellaDocumento []byte) (dominio.CompraHecha, error) {
	v.pedidas++
	if v.err != nil {
		return dominio.CompraHecha{}, v.err
	}
	compra, ok := v.compras[codigo+" "+string(huellaDocumento)]
	if !ok {
		return dominio.CompraHecha{}, dominio.ErrCompraNoEncontrada
	}
	return compra, nil
}

type huellasContadas struct{ pedidas int }

func (h *huellasContadas) Huella(_ context.Context, datos []byte) ([]byte, error) {
	h.pedidas++
	return append([]byte("huella:"), datos...), nil
}

func TestBuscarCompra(t *testing.T) {
	compra := dominio.CompraHecha{Codigo: "K7Q2MP", Origen: "Lima", Destino: "Trujillo", Asientos: []int{12}}
	nuevas := func() (*aplicacion.Consultas, *ventasEnMemoria, *huellasContadas) {
		ventas := &ventasEnMemoria{compras: map[string]dominio.CompraHecha{"K7Q2MP huella:DNI 45678912": compra}}
		huellas := &huellasContadas{}
		return aplicacion.NuevasConsultas(ventas, huellas), ventas, huellas
	}

	t.Run("encuentra la compra con el código y el documento de quien compró", func(t *testing.T) {
		consultas, _, _ := nuevas()

		obtenida, err := consultas.BuscarCompra(t.Context(), dominio.Consulta{Codigo: " k7q2mp", TipoDocumento: "dni", NumeroDocumento: " 45678912 "})

		if err != nil || obtenida.Codigo != "K7Q2MP" {
			t.Errorf("BuscarCompra() = (%q, %v), quiere K7Q2MP", obtenida.Codigo, err)
		}
	})

	t.Run("con otro documento no la encuentra", func(t *testing.T) {
		consultas, _, _ := nuevas()

		_, err := consultas.BuscarCompra(t.Context(), dominio.Consulta{Codigo: "K7Q2MP", TipoDocumento: "DNI", NumeroDocumento: "40000001"})

		if !errors.Is(err, dominio.ErrCompraNoEncontrada) {
			t.Errorf("BuscarCompra() = %v, quiere %v", err, dominio.ErrCompraNoEncontrada)
		}
	})

	t.Run("una consulta mal escrita no llega a KMS ni a la base", func(t *testing.T) {
		consultas, ventas, huellas := nuevas()

		_, err := consultas.BuscarCompra(t.Context(), dominio.Consulta{Codigo: "K7Q", TipoDocumento: "DNI", NumeroDocumento: "45678912"})

		if !errors.Is(err, dominio.ErrCompraNoEncontrada) || huellas.pedidas != 0 || ventas.pedidas != 0 {
			t.Errorf("BuscarCompra() = %v con %d huellas y %d búsquedas, quiere %v sin ninguna", err, huellas.pedidas, ventas.pedidas, dominio.ErrCompraNoEncontrada)
		}
	})

	t.Run("si la base falla lo dice", func(t *testing.T) {
		consultas, ventas, _ := nuevas()
		ventas.err = errors.New("sin base")

		_, err := consultas.BuscarCompra(t.Context(), dominio.Consulta{Codigo: "K7Q2MP", TipoDocumento: "DNI", NumeroDocumento: "45678912"})

		if err == nil || errors.Is(err, dominio.ErrCompraNoEncontrada) {
			t.Errorf("BuscarCompra() = %v, quiere el error de la base", err)
		}
	})
}
