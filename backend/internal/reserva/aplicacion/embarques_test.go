package aplicacion_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	boletodominio "github.com/andr2116d/puriy/backend/internal/boleto/dominio"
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

// verificadorEnMemoria acepta solo la firma que le corresponde al mensaje, como la llave de KMS.
type verificadorEnMemoria struct {
	err       error
	consultas int
}

func firmaDe(mensaje string) []byte {
	return []byte("firma-de-" + mensaje)
}

func (v *verificadorEnMemoria) Verificar(_ context.Context, mensaje, firma []byte) (bool, error) {
	v.consultas++
	return string(firma) == string(firmaDe(string(mensaje))), v.err
}

func TestEscanear(t *testing.T) {
	const venta = "0194f3a2-7c1e-7b52-9a31-5d6c2e8f4a10"
	firmado := func(identificador string) string {
		return boletodominio.ContenidoQR(identificador, firmaDe(identificador))
	}
	escanear := func(t *testing.T, embarcador *embarcadorEnMemoria, verificador *verificadorEnMemoria, codigo string) error {
		t.Helper()
		servicio := aplicacion.NuevosEscaneos(embarcador, verificador, func() time.Time { return ahora })
		return servicio.Escanear(t.Context(), 7, codigo, "agente-1")
	}

	t.Run("embarca el boleto del QR firmado", func(t *testing.T) {
		embarcador := &embarcadorEnMemoria{}
		if err := escanear(t, embarcador, &verificadorEnMemoria{}, firmado(venta+":12")); err != nil {
			t.Fatalf("Escanear() = %v", err)
		}
		if embarcador.salida != 7 || embarcador.venta != venta || embarcador.asiento != 12 || embarcador.hechoPor != "agente-1" || !embarcador.cuando.Equal(ahora) {
			t.Errorf("embarcó (%d, %q, %d, %q, %v)", embarcador.salida, embarcador.venta, embarcador.asiento, embarcador.hechoPor, embarcador.cuando)
		}
	})

	t.Run("ignora los espacios que deja pegar el código", func(t *testing.T) {
		embarcador := &embarcadorEnMemoria{}
		if err := escanear(t, embarcador, &verificadorEnMemoria{}, " "+firmado(venta+":3")+" \n"); err != nil {
			t.Fatalf("Escanear() = %v", err)
		}
		if embarcador.venta != venta || embarcador.asiento != 3 {
			t.Errorf("embarcó (%q, %d)", embarcador.venta, embarcador.asiento)
		}
	})

	t.Run("un QR alterado se rechaza sin tocar la base", func(t *testing.T) {
		otro := firmado(venta + ":12")
		for _, codigo := range []string{
			venta + ":12." + otro[len(otro)-4:],
			strings.Replace(otro, ":12.", ":13.", 1),
			boletodominio.ContenidoQR(venta+":12", firmaDe(venta+":13")),
		} {
			embarcador := &embarcadorEnMemoria{}
			if err := escanear(t, embarcador, &verificadorEnMemoria{}, codigo); !errors.Is(err, dominio.ErrCodigoInvalido) || embarcador.llamadas != 0 {
				t.Errorf("Escanear(%q) = %v, llamadas = %d; quiere %v y 0", codigo, err, embarcador.llamadas, dominio.ErrCodigoInvalido)
			}
		}
	})

	t.Run("un código sin firma o mal escrito se rechaza sin consultar la llave", func(t *testing.T) {
		for _, codigo := range []string{
			"", "basura", venta + ":12", venta + ":12.", "." + string(firmaDe("x")), strings.Repeat("a", 300) + ".abc",
		} {
			embarcador := &embarcadorEnMemoria{}
			verificador := &verificadorEnMemoria{}
			if err := escanear(t, embarcador, verificador, codigo); !errors.Is(err, dominio.ErrCodigoInvalido) || embarcador.llamadas != 0 || verificador.consultas != 0 {
				t.Errorf("Escanear(%q) = %v, llamadas = %d, consultas = %d; quiere %v sin tocar nada", codigo, err, embarcador.llamadas, verificador.consultas, dominio.ErrCodigoInvalido)
			}
		}
	})

	t.Run("un identificador firmado que no es venta y asiento se rechaza", func(t *testing.T) {
		for _, identificador := range []string{venta, venta + ":0", venta + ":03", venta + ":abc", ":3"} {
			embarcador := &embarcadorEnMemoria{}
			if err := escanear(t, embarcador, &verificadorEnMemoria{}, firmado(identificador)); !errors.Is(err, dominio.ErrCodigoInvalido) || embarcador.llamadas != 0 {
				t.Errorf("Escanear(%q) = %v, llamadas = %d; quiere %v y 0", identificador, err, embarcador.llamadas, dominio.ErrCodigoInvalido)
			}
		}
	})

	t.Run("si la llave no responde no embarca ni lo da por inválido", func(t *testing.T) {
		embarcador := &embarcadorEnMemoria{}
		err := escanear(t, embarcador, &verificadorEnMemoria{err: errors.New("KMS no responde")}, firmado(venta+":1"))
		if err == nil || errors.Is(err, dominio.ErrCodigoInvalido) || embarcador.llamadas != 0 {
			t.Errorf("Escanear() = %v, llamadas = %d; quiere el error de la llave, sin embarcar", err, embarcador.llamadas)
		}
	})

	t.Run("devuelve tal cual el motivo del rechazo", func(t *testing.T) {
		embarcador := &embarcadorEnMemoria{alEmbarcar: dominio.ErrBoletoYaUsado}
		if err := escanear(t, embarcador, &verificadorEnMemoria{}, firmado(venta+":1")); !errors.Is(err, dominio.ErrBoletoYaUsado) {
			t.Errorf("Escanear() = %v, quiere %v", err, dominio.ErrBoletoYaUsado)
		}
	})
}
