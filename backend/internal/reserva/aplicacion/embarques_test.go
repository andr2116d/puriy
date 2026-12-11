package aplicacion_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/andr2116d/puriy/backend/internal/reserva/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

type embarcadorEnMemoria struct {
	alEmbarcar error
	llamadas   int
	salida     int64
	venta      string
	asiento    int
	hechoPor   string
	cuando     time.Time
}

func (e *embarcadorEnMemoria) Embarcar(_ context.Context, salidaID int64, ventaID string, asiento int, hechoPor string, ahora time.Time) error {
	e.llamadas++
	e.salida, e.venta, e.asiento, e.hechoPor, e.cuando = salidaID, ventaID, asiento, hechoPor, ahora
	return e.alEmbarcar
}

func TestEscanear(t *testing.T) {
	const venta = "0194f3a2-7c1e-7b52-9a31-5d6c2e8f4a10"
	escanear := func(t *testing.T, embarcador *embarcadorEnMemoria, codigo string) error {
		t.Helper()
		servicio := aplicacion.NuevosEscaneos(embarcador, func() time.Time { return ahora })
		return servicio.Escanear(t.Context(), 7, codigo, "agente-1")
	}

	t.Run("embarca el boleto que dice el código", func(t *testing.T) {
		embarcador := &embarcadorEnMemoria{}
		if err := escanear(t, embarcador, venta+":12"); err != nil {
			t.Fatalf("Escanear() = %v", err)
		}
		if embarcador.salida != 7 || embarcador.venta != venta || embarcador.asiento != 12 || embarcador.hechoPor != "agente-1" || !embarcador.cuando.Equal(ahora) {
			t.Errorf("embarcó (%d, %q, %d, %q, %v)", embarcador.salida, embarcador.venta, embarcador.asiento, embarcador.hechoPor, embarcador.cuando)
		}
	})

	t.Run("ignora los espacios que deja pegar el código", func(t *testing.T) {
		embarcador := &embarcadorEnMemoria{}
		if err := escanear(t, embarcador, " "+venta+":3 \n"); err != nil {
			t.Fatalf("Escanear() = %v", err)
		}
		if embarcador.venta != venta || embarcador.asiento != 3 {
			t.Errorf("embarcó (%q, %d)", embarcador.venta, embarcador.asiento)
		}
	})

	t.Run("un código alterado se rechaza sin tocar la base", func(t *testing.T) {
		for _, codigo := range []string{
			"", "basura", venta, venta + ":", ":3", venta + ":0", venta + ":-1", venta + ":abc",
			venta + ":03", venta + ":+3", venta + ":3:4", strings.Repeat("a", 200) + ":1",
		} {
			embarcador := &embarcadorEnMemoria{}
			if err := escanear(t, embarcador, codigo); !errors.Is(err, dominio.ErrCodigoInvalido) || embarcador.llamadas != 0 {
				t.Errorf("Escanear(%q) = %v, llamadas = %d; quiere %v y 0", codigo, err, embarcador.llamadas, dominio.ErrCodigoInvalido)
			}
		}
	})

	t.Run("devuelve tal cual el motivo del rechazo", func(t *testing.T) {
		embarcador := &embarcadorEnMemoria{alEmbarcar: dominio.ErrBoletoYaUsado}
		if err := escanear(t, embarcador, venta+":1"); !errors.Is(err, dominio.ErrBoletoYaUsado) {
			t.Errorf("Escanear() = %v, quiere %v", err, dominio.ErrBoletoYaUsado)
		}
	})
}
