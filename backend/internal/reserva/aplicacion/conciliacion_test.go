package aplicacion_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/andr2116d/puriy/backend/internal/reserva/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

type cancelacion struct {
	estado dominio.EstadoDePago
	motivo string
	cargo  string
}

type pagosSinResolverEnMemoria struct {
	pagos       map[string]dominio.Pago
	alConfirmar error
	vendidos    map[string]string
	cancelados  map[string]cancelacion
	pedidos     []time.Time
}

func nuevosPagosSinResolver(pagos ...dominio.Pago) *pagosSinResolverEnMemoria {
	p := &pagosSinResolverEnMemoria{pagos: map[string]dominio.Pago{}, vendidos: map[string]string{}, cancelados: map[string]cancelacion{}}
	for _, pago := range pagos {
		p.pagos[pago.ID] = pago
	}
	return p
}

func (p *pagosSinResolverEnMemoria) Pago(_ context.Context, id string) (dominio.Pago, error) {
	pago, ok := p.pagos[id]
	if !ok {
		return dominio.Pago{}, dominio.ErrPagoNoExiste
	}
	return pago, nil
}

// SinResolver devuelve todos los pagos sin resolver y anota hasta cuándo se pidieron.
func (p *pagosSinResolverEnMemoria) SinResolver(_ context.Context, hasta time.Time) ([]dominio.Pago, error) {
	p.pedidos = append(p.pedidos, hasta)
	var pagos []dominio.Pago
	for _, pago := range p.pagos {
		if pago.SinResolver() {
			pagos = append(pagos, pago)
		}
	}
	return pagos, nil
}

func (p *pagosSinResolverEnMemoria) Confirmar(_ context.Context, pago dominio.Pago, cargo string, _ time.Time) (dominio.Pago, error) {
	if p.alConfirmar != nil {
		return dominio.Pago{}, p.alConfirmar
	}
	p.vendidos[pago.ID] = cargo
	pago.Estado = dominio.Aprobado
	p.pagos[pago.ID] = pago
	return pago, nil
}

func (p *pagosSinResolverEnMemoria) Cancelar(_ context.Context, pago dominio.Pago, estado dominio.EstadoDePago, motivo, cargo string) error {
	p.cancelados[pago.ID] = cancelacion{estado: estado, motivo: motivo, cargo: cargo}
	pago.Estado = estado
	p.pagos[pago.ID] = pago
	return nil
}

type devolucionesEnMemoria struct {
	pendientes []dominio.CobroPorDevolver
	alLeer     error
	devueltas  []string
}

func (d *devolucionesEnMemoria) DevolucionesPendientes(context.Context) ([]dominio.CobroPorDevolver, error) {
	return d.pendientes, d.alLeer
}

func (d *devolucionesEnMemoria) Devuelta(_ context.Context, ventaID string) error {
	d.devueltas = append(d.devueltas, ventaID)
	return nil
}

// consultaFalsa falla la devolución de los cargos en rechazar, o todas con devolucion.
type consultaFalsa struct {
	cargos       map[string]dominio.Cargo
	err          error
	devolucion   error
	rechazar     map[string]bool
	consultas    int
	devoluciones []string
}

func (c *consultaFalsa) Consultar(_ context.Context, llave string) (dominio.Cargo, bool, error) {
	c.consultas++
	cargo, ok := c.cargos[llave]
	return cargo, ok, c.err
}

func (c *consultaFalsa) Devolver(_ context.Context, cargo string) error {
	c.devoluciones = append(c.devoluciones, cargo)
	if c.rechazar[cargo] {
		return errors.New("la pasarela no responde")
	}
	return c.devolucion
}

func enRevision(id string) dominio.Pago {
	return dominio.Pago{ID: id, CompraID: "compra-" + id, Estado: dominio.EnRevision, MontoCentimos: 4500}
}

func aprobado(id string) dominio.Cargo {
	return dominio.Cargo{ID: "chr_" + id, Estado: dominio.CargoAprobado}
}

func TestResolverUnPago(t *testing.T) {
	resolver := func(t *testing.T, pagos *pagosSinResolverEnMemoria, pasarela *consultaFalsa, pagoID string) error {
		t.Helper()
		return aplicacion.NuevaConciliacion(pagos, &devolucionesEnMemoria{}, pasarela, func() time.Time { return ahora }).Resolver(t.Context(), pagoID)
	}

	t.Run("aprobado en la pasarela se vende con su cargo", func(t *testing.T) {
		pagos := nuevosPagosSinResolver(enRevision("p1"))
		pasarela := &consultaFalsa{cargos: map[string]dominio.Cargo{"p1": aprobado("p1")}}

		if err := resolver(t, pagos, pasarela, "p1"); err != nil {
			t.Fatalf("Resolver() = %v", err)
		}
		if pagos.vendidos["p1"] != "chr_p1" {
			t.Errorf("vendidos = %v, quiere p1 con chr_p1", pagos.vendidos)
		}
	})

	t.Run("rechazado en la pasarela cancela la compra con su motivo", func(t *testing.T) {
		pagos := nuevosPagosSinResolver(enRevision("p1"))
		pasarela := &consultaFalsa{cargos: map[string]dominio.Cargo{"p1": {ID: "chr_p1", Estado: dominio.CargoRechazado, Motivo: "Fondos insuficientes"}}}

		if err := resolver(t, pagos, pasarela, "p1"); err != nil {
			t.Fatalf("Resolver() = %v", err)
		}
		if quiere := (cancelacion{estado: dominio.Rechazado, motivo: "Fondos insuficientes", cargo: "chr_p1"}); pagos.cancelados["p1"] != quiere {
			t.Errorf("cancelado = %+v, quiere %+v", pagos.cancelados["p1"], quiere)
		}
	})

	t.Run("sin cobro en la pasarela cancela la compra", func(t *testing.T) {
		pagos := nuevosPagosSinResolver(enRevision("p1"))

		if err := resolver(t, pagos, &consultaFalsa{}, "p1"); err != nil {
			t.Fatalf("Resolver() = %v", err)
		}
		if c := pagos.cancelados["p1"]; c.estado != dominio.Rechazado || c.motivo == "" {
			t.Errorf("cancelado = %+v, quiere rechazado con un motivo", c)
		}
	})

	t.Run("si la pasarela todavía no decide, el pago sigue en revisión", func(t *testing.T) {
		pagos := nuevosPagosSinResolver(enRevision("p1"))
		pasarela := &consultaFalsa{cargos: map[string]dominio.Cargo{"p1": {ID: "chr_p1"}}}

		if err := resolver(t, pagos, pasarela, "p1"); err != nil {
			t.Fatalf("Resolver() = %v", err)
		}
		if len(pagos.vendidos)+len(pagos.cancelados) != 0 {
			t.Errorf("vendidos %v y cancelados %v, quiere que no cambie nada", pagos.vendidos, pagos.cancelados)
		}
	})

	t.Run("aprobado con el asiento ya de otra persona se devuelve el dinero", func(t *testing.T) {
		pagos := nuevosPagosSinResolver(enRevision("p1"))
		pagos.alConfirmar = dominio.ErrAsientoPerdido
		pasarela := &consultaFalsa{cargos: map[string]dominio.Cargo{"p1": aprobado("p1")}}

		if err := resolver(t, pagos, pasarela, "p1"); err != nil {
			t.Fatalf("Resolver() = %v", err)
		}
		if len(pasarela.devoluciones) != 1 || pasarela.devoluciones[0] != "chr_p1" {
			t.Errorf("devoluciones = %v, quiere chr_p1", pasarela.devoluciones)
		}
		if c := pagos.cancelados["p1"]; c.estado != dominio.Devuelto || c.cargo != "chr_p1" {
			t.Errorf("cancelado = %+v, quiere devuelto con chr_p1", c)
		}
	})

	t.Run("si la devolución falla, el pago sigue sin resolver para volver a intentarlo", func(t *testing.T) {
		pagos := nuevosPagosSinResolver(enRevision("p1"))
		pagos.alConfirmar = dominio.ErrAsientoPerdido
		pasarela := &consultaFalsa{cargos: map[string]dominio.Cargo{"p1": aprobado("p1")}, devolucion: errors.New("la pasarela no responde")}

		if err := resolver(t, pagos, pasarela, "p1"); err == nil {
			t.Error("Resolver() = nil, quiere el error de la devolución")
		}
		if len(pagos.cancelados) != 0 {
			t.Errorf("cancelados = %v, quiere ninguno: el dinero no se devolvió", pagos.cancelados)
		}
	})

	t.Run("un aviso de un pago que no existe no cambia nada", func(t *testing.T) {
		pagos := nuevosPagosSinResolver()
		pasarela := &consultaFalsa{}

		if err := resolver(t, pagos, pasarela, "falso"); err != nil {
			t.Errorf("Resolver() = %v, quiere nil para no repetir un aviso falso", err)
		}
		if pasarela.consultas != 0 {
			t.Errorf("consultas = %d, quiere 0", pasarela.consultas)
		}
	})

	t.Run("un aviso repetido de un pago ya vendido no vuelve a consultar ni a vender", func(t *testing.T) {
		vendido := enRevision("p1")
		vendido.Estado = dominio.Aprobado
		pagos := nuevosPagosSinResolver(vendido)
		pasarela := &consultaFalsa{cargos: map[string]dominio.Cargo{"p1": aprobado("p1")}}

		if err := resolver(t, pagos, pasarela, "p1"); err != nil {
			t.Fatalf("Resolver() = %v", err)
		}
		if pasarela.consultas != 0 || len(pagos.vendidos) != 0 {
			t.Errorf("consultas %d y vendidos %v, quiere que no cambie nada", pasarela.consultas, pagos.vendidos)
		}
	})

	t.Run("si otro proceso lo resolvió a la vez, no es un error", func(t *testing.T) {
		pagos := nuevosPagosSinResolver(enRevision("p1"))
		pagos.alConfirmar = dominio.ErrPagoResuelto
		pasarela := &consultaFalsa{cargos: map[string]dominio.Cargo{"p1": aprobado("p1")}}

		if err := resolver(t, pagos, pasarela, "p1"); err != nil {
			t.Errorf("Resolver() = %v, quiere nil", err)
		}
	})

	t.Run("si la pasarela no responde, el error vuelve para repetir el aviso", func(t *testing.T) {
		pagos := nuevosPagosSinResolver(enRevision("p1"))
		pasarela := &consultaFalsa{err: errors.New("tiempo de espera agotado")}

		if err := resolver(t, pagos, pasarela, "p1"); err == nil {
			t.Error("Resolver() = nil, quiere el error de la pasarela")
		}
	})
}

func TestConciliar(t *testing.T) {
	pagos := nuevosPagosSinResolver(enRevision("p1"), enRevision("p2"), enRevision("p3"))
	pasarela := &consultaFalsa{cargos: map[string]dominio.Cargo{
		"p1": aprobado("p1"),
		"p2": {ID: "chr_p2"},
		"p3": {ID: "chr_p3", Estado: dominio.CargoRechazado, Motivo: "Tarjeta vencida"},
	}}

	atrasados, err := aplicacion.NuevaConciliacion(pagos, &devolucionesEnMemoria{}, pasarela, func() time.Time { return ahora }).Conciliar(t.Context())

	if err != nil {
		t.Fatalf("Conciliar() = %v", err)
	}
	if pagos.vendidos["p1"] != "chr_p1" || pagos.cancelados["p3"].estado != dominio.Rechazado {
		t.Errorf("vendidos %v y cancelados %v, quiere p1 vendido y p3 rechazado", pagos.vendidos, pagos.cancelados)
	}
	if atrasados != 1 {
		t.Errorf("atrasados = %d, quiere 1: p2 sigue sin resolver", atrasados)
	}
	if quiere := []time.Time{ahora.Add(-dominio.EsperaParaConciliar), ahora.Add(-dominio.PlazoParaResolver)}; len(pagos.pedidos) != 2 || !pagos.pedidos[0].Equal(quiere[0]) || !pagos.pedidos[1].Equal(quiere[1]) {
		t.Errorf("pedidos = %v, quiere los de hace 2 minutos y después los de hace 15", pagos.pedidos)
	}
}

func TestConciliarSigueConLosDemasSiUnoFalla(t *testing.T) {
	pagos := nuevosPagosSinResolver(enRevision("p1"), enRevision("p2"))
	pagos.alConfirmar = errors.New("la base no responde")
	pasarela := &consultaFalsa{cargos: map[string]dominio.Cargo{
		"p1": aprobado("p1"),
		"p2": {ID: "chr_p2", Estado: dominio.CargoRechazado, Motivo: "Fondos insuficientes"},
	}}

	_, err := aplicacion.NuevaConciliacion(pagos, &devolucionesEnMemoria{}, pasarela, func() time.Time { return ahora }).Conciliar(t.Context())

	if err == nil {
		t.Error("Conciliar() = nil, quiere el error del pago que falló")
	}
	if pagos.cancelados["p2"].estado != dominio.Rechazado {
		t.Errorf("cancelados = %v, quiere p2 rechazado aunque p1 falló", pagos.cancelados)
	}
}

func TestConciliarDevuelveLoQueQuedoPendienteAlAnular(t *testing.T) {
	conciliar := func(devoluciones *devolucionesEnMemoria, pasarela *consultaFalsa) error {
		_, err := aplicacion.NuevaConciliacion(nuevosPagosSinResolver(), devoluciones, pasarela, func() time.Time { return ahora }).Conciliar(t.Context())
		return err
	}
	pendientes := []dominio.CobroPorDevolver{{VentaID: "v1", CargoID: "chr_1"}, {VentaID: "v2", CargoID: "chr_2"}}

	t.Run("pide cada devolución y la anota", func(t *testing.T) {
		devoluciones := &devolucionesEnMemoria{pendientes: pendientes}
		pasarela := &consultaFalsa{}

		if err := conciliar(devoluciones, pasarela); err != nil {
			t.Fatalf("Conciliar() = %v", err)
		}
		if diff := cmp.Diff([]string{"chr_1", "chr_2"}, pasarela.devoluciones); diff != "" {
			t.Errorf("devoluciones pedidas (-quiere +obtenido):\n%s", diff)
		}
		if diff := cmp.Diff([]string{"v1", "v2"}, devoluciones.devueltas); diff != "" {
			t.Errorf("ventas anotadas como devueltas (-quiere +obtenido):\n%s", diff)
		}
	})

	t.Run("si la pasarela sigue fallando, anota la venta para que la alarma no se apague", func(t *testing.T) {
		var registro bytes.Buffer
		anterior := slog.Default()
		slog.SetDefault(slog.New(slog.NewJSONHandler(&registro, nil)))
		t.Cleanup(func() { slog.SetDefault(anterior) })

		_ = conciliar(&devolucionesEnMemoria{pendientes: pendientes}, &consultaFalsa{rechazar: map[string]bool{"chr_1": true}})

		if n := strings.Count(registro.String(), `"msg":"devolución pendiente"`); n != 1 || !strings.Contains(registro.String(), `"ventaID":"v1"`) {
			t.Errorf("registro = %s, quiere una devolución pendiente, la de v1", registro.String())
		}
	})

	t.Run("si la pasarela falla con una, sigue con las demás y avisa el error", func(t *testing.T) {
		devoluciones := &devolucionesEnMemoria{pendientes: pendientes}
		pasarela := &consultaFalsa{rechazar: map[string]bool{"chr_1": true}}

		if err := conciliar(devoluciones, pasarela); err == nil {
			t.Error("Conciliar() = nil, quiere el error de la devolución que falló")
		}
		if diff := cmp.Diff([]string{"v2"}, devoluciones.devueltas); diff != "" {
			t.Errorf("ventas anotadas como devueltas (-quiere +obtenido):\n%s", diff)
		}
	})

	t.Run("sin devoluciones pendientes no llama a la pasarela", func(t *testing.T) {
		pasarela := &consultaFalsa{}

		if err := conciliar(&devolucionesEnMemoria{}, pasarela); err != nil {
			t.Fatalf("Conciliar() = %v", err)
		}
		if len(pasarela.devoluciones) != 0 {
			t.Errorf("devoluciones pedidas = %v, quiere ninguna", pasarela.devoluciones)
		}
	})

	t.Run("si no puede leerlas, igual resuelve los pagos y avisa el error", func(t *testing.T) {
		pagos := nuevosPagosSinResolver(enRevision("p1"))
		pasarela := &consultaFalsa{cargos: map[string]dominio.Cargo{"p1": aprobado("p1")}}
		devoluciones := &devolucionesEnMemoria{alLeer: errors.New("la base no responde")}

		_, err := aplicacion.NuevaConciliacion(pagos, devoluciones, pasarela, func() time.Time { return ahora }).Conciliar(t.Context())

		if err == nil {
			t.Error("Conciliar() = nil, quiere el error de leer las devoluciones")
		}
		if pagos.vendidos["p1"] != "chr_p1" {
			t.Errorf("vendidos = %v, quiere p1 vendido", pagos.vendidos)
		}
	})
}
