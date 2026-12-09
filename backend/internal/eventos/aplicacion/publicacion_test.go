package aplicacion_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/andr2116d/puriy/backend/internal/eventos/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/eventos/dominio"
)

type loteEnMemoria struct {
	eventos     []dominio.Guardado
	confirmados int
	errConfirma error
	soltado     bool
}

func (l *loteEnMemoria) Eventos() []dominio.Guardado { return l.eventos }

func (l *loteEnMemoria) Confirmar(_ context.Context, publicados int) error {
	l.confirmados = publicados
	return l.errConfirma
}

func (l *loteEnMemoria) Soltar(context.Context) { l.soltado = true }

type bandejaEnMemoria struct {
	lote    *loteEnMemoria
	err     error
	maximos []int
}

func (b *bandejaEnMemoria) Tomar(_ context.Context, maximo int) (aplicacion.Lote, error) {
	b.maximos = append(b.maximos, maximo)
	if b.err != nil {
		return nil, b.err
	}
	return b.lote, nil
}

type publicadorEnMemoria struct {
	publicados []string
	fallaEn    string
}

var errSNS = errors.New("SNS no responde")

func (p *publicadorEnMemoria) Publicar(_ context.Context, evento dominio.Guardado) error {
	if evento.ID == p.fallaEn {
		return errSNS
	}
	p.publicados = append(p.publicados, evento.ID)
	return nil
}

func guardados(t *testing.T, ids ...string) []dominio.Guardado {
	t.Helper()
	var eventos []dominio.Guardado
	for _, id := range ids {
		evento, err := dominio.Nuevo("ventas", "VentaConfirmada", "compra-1", []byte(`{}`))
		if err != nil {
			t.Fatalf("armar el evento: %v", err)
		}
		eventos = append(eventos, dominio.Guardado{ID: id, Evento: evento})
	}
	return eventos
}

func TestPublicarPendientes(t *testing.T) {
	t.Run("publica en orden y confirma todos", func(t *testing.T) {
		lote := &loteEnMemoria{eventos: guardados(t, "e1", "e2", "e3")}
		bandeja := &bandejaEnMemoria{lote: lote}
		publicador := &publicadorEnMemoria{}

		publicados, err := aplicacion.NuevaPublicacion(bandeja, publicador, 10).PublicarPendientes(t.Context())

		if err != nil || publicados != 3 {
			t.Fatalf("PublicarPendientes() = (%d, %v), quiere (3, nil)", publicados, err)
		}
		if diff := cmp.Diff([]string{"e1", "e2", "e3"}, publicador.publicados); diff != "" {
			t.Errorf("orden de publicación (-quiere +obtenido):\n%s", diff)
		}
		if lote.confirmados != 3 || !lote.soltado {
			t.Errorf("lote confirmado = %d y soltado = %v, quiere 3 y true", lote.confirmados, lote.soltado)
		}
		if diff := cmp.Diff([]int{10}, bandeja.maximos); diff != "" {
			t.Errorf("máximo pedido a la bandeja (-quiere +obtenido):\n%s", diff)
		}
	})

	t.Run("si uno falla, confirma solo los anteriores y no publica los siguientes", func(t *testing.T) {
		lote := &loteEnMemoria{eventos: guardados(t, "e1", "e2", "e3")}
		publicador := &publicadorEnMemoria{fallaEn: "e2"}

		publicados, err := aplicacion.NuevaPublicacion(&bandejaEnMemoria{lote: lote}, publicador, 10).PublicarPendientes(t.Context())

		if !errors.Is(err, errSNS) || publicados != 1 {
			t.Fatalf("PublicarPendientes() = (%d, %v), quiere (1, errSNS)", publicados, err)
		}
		if diff := cmp.Diff([]string{"e1"}, publicador.publicados); diff != "" {
			t.Errorf("publicados (-quiere +obtenido):\n%s", diff)
		}
		if lote.confirmados != 1 {
			t.Errorf("confirmados = %d, quiere 1: e2 y e3 se reintentan después, en el mismo orden", lote.confirmados)
		}
	})

	t.Run("sin pendientes o con otro trabajador publicando no hace nada", func(t *testing.T) {
		lote := &loteEnMemoria{}
		publicador := &publicadorEnMemoria{}

		publicados, err := aplicacion.NuevaPublicacion(&bandejaEnMemoria{lote: lote}, publicador, 10).PublicarPendientes(t.Context())

		if err != nil || publicados != 0 || len(publicador.publicados) != 0 {
			t.Errorf("PublicarPendientes() = (%d, %v) y publicó %v, quiere (0, nil) sin publicar", publicados, err, publicador.publicados)
		}
		if !lote.soltado {
			t.Error("el lote no se soltó, quiere soltarlo siempre")
		}
	})

	t.Run("si no puede tomar los pendientes devuelve el error", func(t *testing.T) {
		errBase := errors.New("base caída")

		_, err := aplicacion.NuevaPublicacion(&bandejaEnMemoria{err: errBase}, &publicadorEnMemoria{}, 10).PublicarPendientes(t.Context())

		if !errors.Is(err, errBase) {
			t.Errorf("PublicarPendientes() = %v, quiere errBase", err)
		}
	})

	t.Run("si no puede confirmar devuelve el error y suelta el lote", func(t *testing.T) {
		errBase := errors.New("base caída")
		lote := &loteEnMemoria{eventos: guardados(t, "e1"), errConfirma: errBase}

		_, err := aplicacion.NuevaPublicacion(&bandejaEnMemoria{lote: lote}, &publicadorEnMemoria{}, 10).PublicarPendientes(t.Context())

		if !errors.Is(err, errBase) || !lote.soltado {
			t.Errorf("PublicarPendientes() = %v y soltado = %v, quiere errBase y true", err, lote.soltado)
		}
	})
}
