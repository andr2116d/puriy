package aplicacion_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/andr2116d/puriy/backend/internal/busqueda/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/busqueda/dominio"
)

const origenFotos = "https://d123.cloudfront.net"

type fichasEnMemoria struct {
	paradas  []dominio.Parada
	terminal dominio.TerminalDeEmbarque
	pisos    []dominio.PisoDelBus
	fotos    []string
	err      error
	pedida   int
}

func (f *fichasEnMemoria) Recorrido(_ context.Context, salidaID int64) ([]dominio.Parada, error) {
	return f.paradas, f.err
}

func (f *fichasEnMemoria) TerminalDeEmbarque(_ context.Context, _ int64, sube int) (dominio.TerminalDeEmbarque, error) {
	f.pedida = sube
	return f.terminal, f.err
}

func (f *fichasEnMemoria) PisosDelBus(context.Context, int64) ([]dominio.PisoDelBus, error) {
	return f.pisos, f.err
}

func (f *fichasEnMemoria) FotosDelBus(context.Context, int64) ([]string, error) {
	return f.fotos, f.err
}

func limaTrujilloChiclayo(t *testing.T) []dominio.Parada {
	t.Helper()
	sale := enLima(t, "2026-12-10 20:00")
	return []dominio.Parada{
		{Orden: 1, Ciudad: "Lima", Terminal: "Terminal Lima", Hora: sale},
		{Orden: 2, Ciudad: "Trujillo", Terminal: "Terminal Trujillo", Hora: sale.Add(9 * time.Hour)},
		{Orden: 3, Ciudad: "Chiclayo", Terminal: "Terminal Chiclayo", Hora: sale.Add(13 * time.Hour)},
	}
}

func TestFichaDelViaje(t *testing.T) {
	trujillo := dominio.TerminalDeEmbarque{Nombre: "Terminal Trujillo", Ciudad: "Trujillo", Direccion: "Av. España 2650"}
	base := &fichasEnMemoria{paradas: limaTrujilloChiclayo(t), terminal: trujillo}

	ficha, err := aplicacion.NuevaFicha(base, origenFotos).Ficha(t.Context(), 7, 2, 3)
	if err != nil {
		t.Fatalf("Ficha() = %v", err)
	}

	if base.pedida != 2 {
		t.Errorf("pidió la terminal de la parada %d, quiere la 2, donde sube", base.pedida)
	}
	if diff := cmp.Diff(trujillo, ficha.Embarque); diff != "" {
		t.Errorf("Embarque (-quiere +tiene):\n%s", diff)
	}
	if quiere := enLima(t, "2026-12-11 04:30"); !ficha.Presentarse.Equal(quiere) {
		t.Errorf("Presentarse = %v, quiere %v", ficha.Presentarse, quiere)
	}
	if !ficha.Recorrido[1].Sube || !ficha.Recorrido[2].Baja || ficha.SalidaID != 7 {
		t.Errorf("Recorrido = %+v, quiere Trujillo marcado para subir y Chiclayo para bajar", ficha.Recorrido)
	}
}

func TestFichaDeUnViajeQueNoExiste(t *testing.T) {
	pruebas := []struct {
		nombre     string
		base       *fichasEnMemoria
		sube, baja int
	}{
		{nombre: "la salida no existe", base: &fichasEnMemoria{err: dominio.ErrViajeNoEncontrado}, sube: 2, baja: 3},
		{nombre: "la ruta no pasa por esas paradas", base: &fichasEnMemoria{paradas: limaTrujilloChiclayo(t)}, sube: 2, baja: 9},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			if _, err := aplicacion.NuevaFicha(p.base, origenFotos).Ficha(t.Context(), 7, p.sube, p.baja); !errors.Is(err, dominio.ErrViajeNoEncontrado) {
				t.Errorf("Ficha() = %v, quiere %v", err, dominio.ErrViajeNoEncontrado)
			}
		})
	}
}

func TestFichaConLosPisosDelBus(t *testing.T) {
	pisos := []dominio.PisoDelBus{{Numero: 1, TipoAsiento: "Cama 160°", Asientos: 12}, {Numero: 2, TipoAsiento: "Cama 140°", Asientos: 40}}
	base := &fichasEnMemoria{paradas: limaTrujilloChiclayo(t), pisos: pisos}

	ficha, err := aplicacion.NuevaFicha(base, origenFotos).Ficha(t.Context(), 7, 2, 3)
	if err != nil {
		t.Fatalf("Ficha() = %v", err)
	}

	if diff := cmp.Diff(pisos, ficha.Pisos); diff != "" {
		t.Errorf("Pisos (-quiere +tiene):\n%s", diff)
	}
}

func TestFichaConLasFotosDelBus(t *testing.T) {
	base := &fichasEnMemoria{paradas: limaTrujilloChiclayo(t), fotos: []string{"originales/buses/1/a.png", "fotos/800/buses/1/suelta.jpg"}}

	ficha, err := aplicacion.NuevaFicha(base, origenFotos).Ficha(t.Context(), 7, 2, 3)
	if err != nil {
		t.Fatalf("Ficha() = %v", err)
	}

	quiere := []dominio.FotoDelBus{{Versiones: []dominio.VersionDeFoto{
		{Ancho: 400, Clave: "fotos/400/buses/1/a.jpg", URL: origenFotos + "/fotos/400/buses/1/a.jpg"},
		{Ancho: 800, Clave: "fotos/800/buses/1/a.jpg", URL: origenFotos + "/fotos/800/buses/1/a.jpg"},
	}}}
	if diff := cmp.Diff(quiere, ficha.Fotos); diff != "" {
		t.Errorf("Fotos, sin la que no es una original (-quiere +tiene):\n%s", diff)
	}
}
