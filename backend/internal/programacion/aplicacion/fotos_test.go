package aplicacion_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"

	fotodominio "github.com/andr2116d/puriy/backend/internal/foto/dominio"
	"github.com/andr2116d/puriy/backend/internal/programacion/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/programacion/dominio"
)

type firmadorFalso struct {
	falla error
}

func (f firmadorFalso) FirmarSubida(_ context.Context, clave, tipoContenido string) (string, error) {
	return "https://medios.example/" + clave + "?tipo=" + tipoContenido, f.falla
}

func TestPedirSubida(t *testing.T) {
	nombre := func() string { return "ABC123" }
	preparar := func() *baseEnMemoria {
		base := nuevaBase()
		base.buses[7] = asientosHasta(36)
		return base
	}

	t.Run("da un enlace para subir el original y registra la foto", func(t *testing.T) {
		base := preparar()

		subida, err := aplicacion.NuevasFotos(base, firmadorFalso{}, nombre).PedirSubida(t.Context(), "admin-1", 7, "image/png")
		if err != nil {
			t.Fatalf("PedirSubida() = %v, quiere nil", err)
		}

		quiere := aplicacion.Subida{URL: "https://medios.example/originales/buses/7/ABC123.png?tipo=image/png", Clave: "originales/buses/7/ABC123.png"}
		if diff := cmp.Diff(quiere, subida); diff != "" {
			t.Errorf("PedirSubida() (-quiere +obtenido):\n%s", diff)
		}
		if base.fotos[subida.Clave] != 7 || len(base.cambios) != 1 || base.cambios[0].HechoPor != "admin-1" {
			t.Errorf("fotos = %v y cambios = %v, quiere la foto del bus 7 y un cambio de admin-1", base.fotos, base.cambios)
		}
	})

	pruebas := []struct {
		nombre   string
		busID    int64
		tipo     string
		firmador firmadorFalso
		quiere   error
	}{
		{nombre: "un formato que no es JPEG ni PNG", busID: 7, tipo: "image/gif", quiere: fotodominio.ErrFormatoNoSoportado},
		{nombre: "un bus que no existe", busID: 99, tipo: "image/jpeg", quiere: dominio.ErrNoExiste},
		{nombre: "no se pudo firmar el enlace", busID: 7, tipo: "image/jpeg", firmador: firmadorFalso{falla: errBaseCaida}, quiere: errBaseCaida},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			base := preparar()

			_, err := aplicacion.NuevasFotos(base, p.firmador, nombre).PedirSubida(t.Context(), "admin-1", p.busID, p.tipo)
			if !errors.Is(err, p.quiere) || len(base.fotos) != 0 {
				t.Errorf("PedirSubida() = %v con fotos %v, quiere %v sin fotos", err, base.fotos, p.quiere)
			}
		})
	}
}
