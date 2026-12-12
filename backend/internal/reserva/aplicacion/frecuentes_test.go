package aplicacion_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/andr2116d/puriy/backend/internal/reserva/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

type frecuentesEnMemoria struct {
	datos   [][]byte
	err     error
	titular string
	limite  int
}

func (f *frecuentesEnMemoria) PasajerosFrecuentes(_ context.Context, titular string, limite int) ([][]byte, error) {
	f.titular, f.limite = titular, limite
	return f.datos, f.err
}

// descifradorFalso devuelve los datos tal cual, como si ya estuvieran descifrados.
type descifradorFalso struct{ err error }

func (d descifradorFalso) Descifrar(_ context.Context, cifrado []byte) ([]byte, error) {
	return cifrado, d.err
}

func TestMisPasajeros(t *testing.T) {
	ana := dominio.Pasajero{TipoDocumento: "DNI", NumeroDocumento: "45678912", Nombres: "Ana", Apellidos: "Torres", Nacimiento: time.Date(1990, 3, 2, 0, 0, 0, 0, time.UTC)}
	conAsiento := ana
	conAsiento.Asiento = 12
	datos, err := json.Marshal(conAsiento)
	if err != nil {
		t.Fatalf("Marshal() = %v", err)
	}

	t.Run("devuelve los datos de cada uno sin el asiento que tuvo", func(t *testing.T) {
		lector := &frecuentesEnMemoria{datos: [][]byte{datos}}
		pasajeros, err := aplicacion.NuevosMisPasajeros(lector, descifradorFalso{}).Listar(t.Context(), "ana")
		if err != nil {
			t.Fatalf("Listar() = %v", err)
		}
		if diff := cmp.Diff([]dominio.Pasajero{ana}, pasajeros); diff != "" {
			t.Errorf("Listar() (-quiere +obtiene):\n%s", diff)
		}
		if lector.titular != dominio.TitularDeCuenta("ana") || lector.limite != dominio.MaximoDeFrecuentes {
			t.Errorf("leyó %d de %q, quiere %d de la cuenta de ana", lector.limite, lector.titular, dominio.MaximoDeFrecuentes)
		}
	})

	t.Run("quien nunca compró no tiene ninguno", func(t *testing.T) {
		pasajeros, err := aplicacion.NuevosMisPasajeros(&frecuentesEnMemoria{}, descifradorFalso{}).Listar(t.Context(), "ana")
		if err != nil || len(pasajeros) != 0 {
			t.Errorf("Listar() = %+v, %v; quiere ninguno", pasajeros, err)
		}
	})

	fallo := errors.New("no responde")
	for nombre, servicio := range map[string]*aplicacion.MisPasajeros{
		"si la base falla, devuelve el error":   aplicacion.NuevosMisPasajeros(&frecuentesEnMemoria{err: fallo}, descifradorFalso{}),
		"si la llave falla, devuelve el error":  aplicacion.NuevosMisPasajeros(&frecuentesEnMemoria{datos: [][]byte{datos}}, descifradorFalso{err: fallo}),
		"si los datos no se entienden, también": aplicacion.NuevosMisPasajeros(&frecuentesEnMemoria{datos: [][]byte{[]byte("{")}}, descifradorFalso{}),
	} {
		t.Run(nombre, func(t *testing.T) {
			if _, err := servicio.Listar(t.Context(), "ana"); err == nil {
				t.Error("Listar() = nil, quiere un error")
			}
		})
	}
}
