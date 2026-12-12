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

type intentosEnMemoria struct {
	fallos     map[string]int
	bloqueadas map[string]bool
	err        error
}

func (i *intentosEnMemoria) Bloqueada(_ context.Context, conexion string) (bool, error) {
	return i.bloqueadas[conexion], i.err
}

func (i *intentosEnMemoria) SumarFallo(_ context.Context, conexion string) error {
	if i.err != nil {
		return i.err
	}
	i.fallos[conexion]++
	return nil
}

const conexion = "200.1.1.1"

func TestBuscarCompra(t *testing.T) {
	compra := dominio.CompraHecha{Codigo: "K7Q2MP", Origen: "Lima", Destino: "Trujillo", Asientos: []int{12}}
	nuevas := func() (*aplicacion.Consultas, *ventasEnMemoria, *huellasContadas, *intentosEnMemoria) {
		ventas := &ventasEnMemoria{compras: map[string]dominio.CompraHecha{"K7Q2MP huella:DNI 45678912": compra}}
		huellas := &huellasContadas{}
		intentos := &intentosEnMemoria{fallos: map[string]int{}, bloqueadas: map[string]bool{}}
		return aplicacion.NuevasConsultas(ventas, huellas, intentos), ventas, huellas, intentos
	}

	t.Run("encuentra la compra con el código y el documento de quien compró", func(t *testing.T) {
		consultas, _, _, intentos := nuevas()

		obtenida, err := consultas.BuscarCompra(t.Context(), conexion, dominio.Consulta{Codigo: " k7q2mp", TipoDocumento: "dni", NumeroDocumento: " 45678912 "})

		if err != nil || obtenida.Codigo != "K7Q2MP" || intentos.fallos[conexion] != 0 {
			t.Errorf("BuscarCompra() = (%q, %v) con %d fallos, quiere K7Q2MP sin fallos", obtenida.Codigo, err, intentos.fallos[conexion])
		}
	})

	t.Run("con otro documento no la encuentra", func(t *testing.T) {
		consultas, _, _, intentos := nuevas()

		_, err := consultas.BuscarCompra(t.Context(), conexion, dominio.Consulta{Codigo: "K7Q2MP", TipoDocumento: "DNI", NumeroDocumento: "40000001"})

		if !errors.Is(err, dominio.ErrCompraNoEncontrada) || intentos.fallos[conexion] != 1 {
			t.Errorf("BuscarCompra() = %v con %d fallos, quiere %v y un fallo", err, intentos.fallos[conexion], dominio.ErrCompraNoEncontrada)
		}
	})

	t.Run("una consulta mal escrita no llega a KMS ni a la base", func(t *testing.T) {
		consultas, ventas, huellas, intentos := nuevas()

		_, err := consultas.BuscarCompra(t.Context(), conexion, dominio.Consulta{Codigo: "K7Q", TipoDocumento: "DNI", NumeroDocumento: "45678912"})

		if !errors.Is(err, dominio.ErrCompraNoEncontrada) || huellas.pedidas != 0 || ventas.pedidas != 0 || intentos.fallos[conexion] != 1 {
			t.Errorf("BuscarCompra() = %v con %d huellas, %d búsquedas y %d fallos, quiere %v, un fallo y ninguna búsqueda", err, huellas.pedidas, ventas.pedidas, intentos.fallos[conexion], dominio.ErrCompraNoEncontrada)
		}
	})

	t.Run("si la base falla lo dice", func(t *testing.T) {
		consultas, ventas, _, intentos := nuevas()
		ventas.err = errors.New("sin base")

		_, err := consultas.BuscarCompra(t.Context(), conexion, dominio.Consulta{Codigo: "K7Q2MP", TipoDocumento: "DNI", NumeroDocumento: "45678912"})

		if err == nil || errors.Is(err, dominio.ErrCompraNoEncontrada) || intentos.fallos[conexion] != 0 {
			t.Errorf("BuscarCompra() = %v con %d fallos, quiere el error de la base sin contarlo como fallo", err, intentos.fallos[conexion])
		}
	})

	t.Run("una conexión bloqueada no busca aunque traiga el código y el documento correctos", func(t *testing.T) {
		consultas, ventas, huellas, intentos := nuevas()
		intentos.bloqueadas[conexion] = true

		_, err := consultas.BuscarCompra(t.Context(), conexion, dominio.Consulta{Codigo: "K7Q2MP", TipoDocumento: "DNI", NumeroDocumento: "45678912"})

		if !errors.Is(err, dominio.ErrDemasiadosIntentos) || huellas.pedidas != 0 || ventas.pedidas != 0 {
			t.Errorf("BuscarCompra() = %v con %d huellas y %d búsquedas, quiere %v sin ninguna", err, huellas.pedidas, ventas.pedidas, dominio.ErrDemasiadosIntentos)
		}
	})

	t.Run("los fallos de una conexión no cuentan para otra", func(t *testing.T) {
		consultas, _, _, intentos := nuevas()

		_, err := consultas.BuscarCompra(t.Context(), "200.9.9.9", dominio.Consulta{Codigo: "ZZZZZZ", TipoDocumento: "DNI", NumeroDocumento: "45678912"})

		if !errors.Is(err, dominio.ErrCompraNoEncontrada) || intentos.fallos["200.9.9.9"] != 1 || intentos.fallos[conexion] != 0 {
			t.Errorf("BuscarCompra() = %v con fallos %v, quiere %v y un fallo solo para 200.9.9.9", err, intentos.fallos, dominio.ErrCompraNoEncontrada)
		}
	})

	t.Run("sin saber los intentos no busca", func(t *testing.T) {
		consultas, ventas, _, intentos := nuevas()
		intentos.err = errors.New("sin valkey")

		_, err := consultas.BuscarCompra(t.Context(), conexion, dominio.Consulta{Codigo: "K7Q2MP", TipoDocumento: "DNI", NumeroDocumento: "45678912"})

		if err == nil || ventas.pedidas != 0 {
			t.Errorf("BuscarCompra() = %v con %d búsquedas, quiere un error sin buscar", err, ventas.pedidas)
		}
	})
}
