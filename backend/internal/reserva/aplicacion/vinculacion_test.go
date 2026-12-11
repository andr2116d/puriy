package aplicacion_test

import (
	"context"
	"errors"
	"testing"

	"github.com/andr2116d/puriy/backend/internal/reserva/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

type vinculosEnMemoria struct {
	titular, correo, documento string
	pasadas                    int
	err                        error
}

func (v *vinculosEnMemoria) PasarALaCuenta(_ context.Context, titular string, huellaCorreo, huellaDocumento []byte) (int, error) {
	v.titular, v.correo, v.documento = titular, string(huellaCorreo), string(huellaDocumento)
	return v.pasadas, v.err
}

func TestVincular(t *testing.T) {
	cuenta := dominio.CuentaConfirmada{UsuarioID: "sub-1", Correo: " Ana@Correo.test", TipoDocumento: "dni", NumeroDocumento: "45678912 "}

	t.Run("pasa a la cuenta las compras de su correo y su documento", func(t *testing.T) {
		vinculos := &vinculosEnMemoria{pasadas: 2}

		pasadas, err := aplicacion.NuevaVinculacion(vinculos, &huellasContadas{}).Vincular(t.Context(), cuenta)

		if err != nil || pasadas != 2 {
			t.Fatalf("Vincular() = (%d, %v), quiere (2, nil)", pasadas, err)
		}
		if vinculos.titular != "cuenta:sub-1" || vinculos.correo != "huella:ana@correo.test" || vinculos.documento != "huella:DNI 45678912" {
			t.Errorf("PasarALaCuenta(%q, %q, %q), quiere la cuenta y las huellas normalizadas", vinculos.titular, vinculos.correo, vinculos.documento)
		}
	})

	t.Run("una cuenta incompleta no busca nada", func(t *testing.T) {
		vinculos := &vinculosEnMemoria{}
		huellas := &huellasContadas{}
		incompleta := cuenta
		incompleta.UsuarioID = ""

		_, err := aplicacion.NuevaVinculacion(vinculos, huellas).Vincular(t.Context(), incompleta)

		if !errors.Is(err, dominio.ErrCuentaIncompleta) || huellas.pedidas != 0 || vinculos.titular != "" {
			t.Errorf("Vincular() = %v con %d huellas, quiere %v sin buscar", err, huellas.pedidas, dominio.ErrCuentaIncompleta)
		}
	})

	t.Run("si la base falla lo dice para volver a intentar", func(t *testing.T) {
		vinculos := &vinculosEnMemoria{err: errors.New("sin base")}

		if _, err := aplicacion.NuevaVinculacion(vinculos, &huellasContadas{}).Vincular(t.Context(), cuenta); err == nil {
			t.Error("Vincular() = nil, quiere el error de la base")
		}
	})
}
