package aplicacion_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	caja "github.com/andr2116d/puriy/backend/internal/caja/dominio"
	correo "github.com/andr2116d/puriy/backend/internal/correo/dominio"
	"github.com/andr2116d/puriy/backend/internal/reserva/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

type ventasDeAgente struct {
	err     error
	medio   caja.Medio
	secreto string
}

func (v *ventasDeAgente) VenderEnCaja(_ context.Context, compraID, agenteID string, medio caja.Medio, monto int64, _ time.Time) (dominio.Pago, error) {
	v.medio = medio
	return dominio.Pago{CompraID: compraID, Titular: agenteID, MontoCentimos: monto, Estado: dominio.Aprobado, Codigo: "K7Q2MP"}, v.err
}

func (v *ventasDeAgente) Enlazar(_ context.Context, _, _, secreto string, ahora time.Time) (aplicacion.Enlazada, error) {
	v.secreto = secreto
	return aplicacion.Enlazada{Origen: "Trujillo", Destino: "Lima", MontoCentimos: 90_00, VenceEn: ahora.Add(caja.VigenciaDelEnlace), Contacto: []byte(`{"Correo":"ana@correo.pe"}`)}, v.err
}

// sinCifrar devuelve los datos tal cual.
type sinCifrar struct{}

func (sinCifrar) Descifrar(_ context.Context, cifrado []byte) ([]byte, error) { return cifrado, nil }

type carteroEnMemoria struct {
	err     error
	mandado correo.Correo
}

func (c *carteroEnMemoria) Mandar(_ context.Context, correo correo.Correo) error {
	c.mandado = correo
	return c.err
}

func mostrador(ventas *ventasDeAgente, cartero *carteroEnMemoria) *aplicacion.Mostrador {
	return aplicacion.NuevoMostrador(ventas, sinCifrar{}, cartero, "https://puriy.pe", func() string { return "s3creto" },
		func() time.Time { return time.Date(2027, 1, 10, 15, 0, 0, 0, time.UTC) })
}

func TestVenderEnElMostrador(t *testing.T) {
	t.Run("vende con lo que recibe el agente", func(t *testing.T) {
		for _, medio := range caja.MediosDeCaja() {
			ventas := &ventasDeAgente{}
			pago, err := mostrador(ventas, nil).Vender(t.Context(), "c-1", "luis", medio, 45_00)
			if err != nil || pago.Codigo != "K7Q2MP" || ventas.medio != medio {
				t.Errorf("Vender(%s) = (%+v, %v)", medio, pago, err)
			}
		}
	})

	t.Run("no anota como cobrado en la terminal lo que cobra la pasarela", func(t *testing.T) {
		ventas := &ventasDeAgente{}
		for _, medio := range []caja.Medio{caja.EnLinea, "", "cheque"} {
			if _, err := mostrador(ventas, nil).Vender(t.Context(), "c-1", "luis", medio, 45_00); !errors.Is(err, caja.ErrMontoInvalido) || ventas.medio != "" {
				t.Errorf("Vender(%q) = %v, quiere %v sin vender", medio, err, caja.ErrMontoInvalido)
			}
		}
	})

	t.Run("un asiento que ya es de otro se dice como ocupado, porque no se cobró por la pasarela", func(t *testing.T) {
		_, err := mostrador(&ventasDeAgente{err: dominio.ErrAsientoPerdido}, nil).Vender(t.Context(), "c-1", "luis", caja.Efectivo, 45_00)
		if !errors.Is(err, dominio.ErrAsientoOcupado) {
			t.Errorf("Vender() = %v, quiere %v", err, dominio.ErrAsientoOcupado)
		}
	})
}

func TestEnlazar(t *testing.T) {
	t.Run("manda el enlace al correo del cliente y se lo da al agente", func(t *testing.T) {
		ventas, cartero := &ventasDeAgente{}, &carteroEnMemoria{}

		enlace, err := mostrador(ventas, cartero).Enlazar(t.Context(), "c-1", "luis")

		if err != nil || !enlace.CorreoEnviado || enlace.Direccion != "https://puriy.pe/pagar/c-1#s3creto" || ventas.secreto != "s3creto" {
			t.Errorf("Enlazar() = (%+v, %v)", enlace, err)
		}
		if cartero.mandado.Para != "ana@correo.pe" || !strings.Contains(cartero.mandado.Texto, enlace.Direccion) {
			t.Errorf("correo = %+v, quiere el enlace a ana@correo.pe", cartero.mandado)
		}
	})

	t.Run("si el correo no sale el agente igual recibe el enlace", func(t *testing.T) {
		enlace, err := mostrador(&ventasDeAgente{}, &carteroEnMemoria{err: errors.New("SES no responde")}).Enlazar(t.Context(), "c-1", "luis")
		if err != nil || enlace.CorreoEnviado || enlace.Direccion == "" {
			t.Errorf("Enlazar() = (%+v, %v), quiere el enlace sin correo", enlace, err)
		}
	})

	t.Run("sin caja no hay enlace ni correo", func(t *testing.T) {
		cartero := &carteroEnMemoria{}
		if _, err := mostrador(&ventasDeAgente{err: caja.ErrSinCaja}, cartero).Enlazar(t.Context(), "c-1", "luis"); !errors.Is(err, caja.ErrSinCaja) || cartero.mandado.Para != "" {
			t.Errorf("Enlazar() = %v, quiere %v sin correo", err, caja.ErrSinCaja)
		}
	})
}
