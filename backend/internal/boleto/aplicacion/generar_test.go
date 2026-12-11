package aplicacion_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/andr2116d/puriy/backend/internal/boleto/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/boleto/dominio"
)

var ahora = time.Date(2027, 1, 5, 15, 0, 0, 0, time.UTC)

const ventaID = "0190f2a4-7b1e-7c3d-9a2f-3c4d5e6f7a8b"

type repositorioEnMemoria struct {
	venta    aplicacion.Venta
	alLeer   error
	alAnotar error
	anotados []aplicacion.Archivo
	llamadas int
	cuando   time.Time
}

func (r *repositorioEnMemoria) Venta(_ context.Context, id string) (aplicacion.Venta, error) {
	if r.alLeer != nil {
		return aplicacion.Venta{}, r.alLeer
	}
	if id != r.venta.ID {
		return aplicacion.Venta{}, aplicacion.ErrVentaNoExiste
	}
	return r.venta, nil
}

func (r *repositorioEnMemoria) Anotar(_ context.Context, id string, archivos []aplicacion.Archivo, cuando time.Time) error {
	r.llamadas++
	r.anotados, r.cuando = archivos, cuando
	return r.alAnotar
}

// descifradorFalso devuelve el texto tal cual, sin el prefijo que hace de cifrado.
type descifradorFalso struct{ err error }

func (d descifradorFalso) Descifrar(_ context.Context, datos []byte) ([]byte, error) {
	return []byte(strings.TrimPrefix(string(datos), "cifrado:")), d.err
}

type firmadorFalso struct {
	err      error
	firmados []string
}

func (f *firmadorFalso) Firmar(_ context.Context, mensaje []byte) ([]byte, error) {
	f.firmados = append(f.firmados, string(mensaje))
	return []byte("firma"), f.err
}

type dibujanteFalso struct{ boletos []dominio.Boleto }

func (d *dibujanteFalso) Dibujar(b dominio.Boleto, qr string) ([]byte, error) {
	d.boletos = append(d.boletos, b)
	return []byte("PDF de " + b.Identificador() + " con " + qr), nil
}

type almacenFalso struct {
	err      error
	guardado map[string]string
}

func (a *almacenFalso) Guardar(_ context.Context, clave string, contenido []byte, tipo string) error {
	if a.err != nil {
		return a.err
	}
	if a.guardado == nil {
		a.guardado = map[string]string{}
	}
	a.guardado[clave] = tipo + " " + string(contenido)
	return nil
}

func cifrado(t *testing.T, nombres, apellidos, documento string) []byte {
	t.Helper()
	datos, err := json.Marshal(map[string]string{"TipoDocumento": "DNI", "NumeroDocumento": documento, "Nombres": nombres, "Apellidos": apellidos})
	if err != nil {
		t.Fatal(err)
	}
	return append([]byte("cifrado:"), datos...)
}

func venta(t *testing.T) aplicacion.Venta {
	return aplicacion.Venta{
		ID: ventaID, Codigo: "K7Q2MP", Origen: "Lima", Destino: "Trujillo", Terminal: "Terminal Lima Norte",
		Sale: time.Date(2027, 1, 10, 20, 0, 0, 0, time.UTC),
		Asientos: []aplicacion.Asiento{
			{Numero: 12, Piso: 1, Servicio: "Cama 160°", PrecioCentimos: 4500, Datos: cifrado(t, "Ana María", "Quispe Rojas", "45678912")},
			{Numero: 13, Piso: 1, Servicio: "Cama 160°", PrecioCentimos: 4500, Datos: cifrado(t, "Luis", "Quispe", "71234567")},
		},
	}
}

type piezas struct {
	repositorio *repositorioEnMemoria
	firmador    *firmadorFalso
	dibujante   *dibujanteFalso
	almacen     *almacenFalso
	descifrador descifradorFalso
}

func nuevasPiezas(t *testing.T) *piezas {
	return &piezas{repositorio: &repositorioEnMemoria{venta: venta(t)}, firmador: &firmadorFalso{}, dibujante: &dibujanteFalso{}, almacen: &almacenFalso{}}
}

func (p *piezas) generar(t *testing.T, id string) error {
	t.Helper()
	generador := aplicacion.NuevoGenerador(p.repositorio, p.descifrador, p.firmador, p.dibujante, p.almacen, func() time.Time { return ahora })
	return generador.Generar(t.Context(), id)
}

func TestGenerar(t *testing.T) {
	t.Run("un boleto por pasajero, con su QR firmado, y los anota", func(t *testing.T) {
		p := nuevasPiezas(t)
		if err := p.generar(t, ventaID); err != nil {
			t.Fatalf("Generar() = %v", err)
		}
		if diff := cmp.Diff([]string{ventaID + ":12", ventaID + ":13"}, p.firmador.firmados); diff != "" {
			t.Errorf("firmados (-quiere +obtenido):\n%s", diff)
		}
		quiere := map[string]string{
			"boletos/" + ventaID + "/12.pdf": "application/pdf PDF de " + ventaID + ":12 con " + dominio.ContenidoQR(ventaID+":12", []byte("firma")),
			"boletos/" + ventaID + "/13.pdf": "application/pdf PDF de " + ventaID + ":13 con " + dominio.ContenidoQR(ventaID+":13", []byte("firma")),
		}
		if diff := cmp.Diff(quiere, p.almacen.guardado); diff != "" {
			t.Errorf("guardado (-quiere +obtenido):\n%s", diff)
		}
		anotados := []aplicacion.Archivo{{Asiento: 12, Clave: "boletos/" + ventaID + "/12.pdf"}, {Asiento: 13, Clave: "boletos/" + ventaID + "/13.pdf"}}
		if diff := cmp.Diff(anotados, p.repositorio.anotados); diff != "" || !p.repositorio.cuando.Equal(ahora) {
			t.Errorf("anotados (-quiere +obtenido):\n%s, cuando = %v", diff, p.repositorio.cuando)
		}
	})

	t.Run("cada boleto lleva los datos de su pasajero", func(t *testing.T) {
		p := nuevasPiezas(t)
		if err := p.generar(t, ventaID); err != nil {
			t.Fatalf("Generar() = %v", err)
		}
		quiere := dominio.Boleto{
			VentaID: ventaID, Codigo: "K7Q2MP", Asiento: 13, Piso: 1, Servicio: "Cama 160°",
			Nombres: "Luis", Apellidos: "Quispe", TipoDocumento: "DNI", NumeroDocumento: "71234567",
			Origen: "Lima", Destino: "Trujillo", Terminal: "Terminal Lima Norte",
			Sale: time.Date(2027, 1, 10, 20, 0, 0, 0, time.UTC), PrecioCentimos: 4500,
		}
		if diff := cmp.Diff(quiere, p.dibujante.boletos[1]); diff != "" {
			t.Errorf("boleto (-quiere +obtenido):\n%s", diff)
		}
	})

	t.Run("si llega dos veces, solo hace los que faltan", func(t *testing.T) {
		p := nuevasPiezas(t)
		p.repositorio.venta.Asientos[0].Generado = true
		if err := p.generar(t, ventaID); err != nil {
			t.Fatalf("Generar() = %v", err)
		}
		if diff := cmp.Diff([]string{ventaID + ":13"}, p.firmador.firmados); diff != "" {
			t.Errorf("firmados (-quiere +obtenido):\n%s", diff)
		}
	})

	t.Run("si ya estaban todos, no hace nada", func(t *testing.T) {
		p := nuevasPiezas(t)
		for i := range p.repositorio.venta.Asientos {
			p.repositorio.venta.Asientos[i].Generado = true
		}
		if err := p.generar(t, ventaID); err != nil || p.repositorio.llamadas != 0 || len(p.almacen.guardado) != 0 {
			t.Errorf("Generar() = %v, anotó %d veces y guardó %d", err, p.repositorio.llamadas, len(p.almacen.guardado))
		}
	})

	t.Run("una venta anulada antes de generarlos ya no tiene boletos", func(t *testing.T) {
		p := nuevasPiezas(t)
		p.repositorio.venta.Asientos = nil
		if err := p.generar(t, ventaID); err != nil || p.repositorio.llamadas != 0 || len(p.almacen.guardado) != 0 {
			t.Errorf("Generar() = %v, anotó %d veces y guardó %d", err, p.repositorio.llamadas, len(p.almacen.guardado))
		}
	})

	t.Run("una venta que no existe es un error", func(t *testing.T) {
		if err := nuevasPiezas(t).generar(t, "otra"); !errors.Is(err, aplicacion.ErrVentaNoExiste) {
			t.Errorf("Generar() = %v, quiere %v", err, aplicacion.ErrVentaNoExiste)
		}
	})

	fallas := []struct {
		nombre string
		romper func(*piezas)
	}{
		{nombre: "la base no responde", romper: func(p *piezas) { p.repositorio.alLeer = errors.New("sin conexión") }},
		{nombre: "KMS no descifra", romper: func(p *piezas) { p.descifrador.err = errors.New("sin permiso") }},
		{nombre: "KMS no firma", romper: func(p *piezas) { p.firmador.err = errors.New("sin permiso") }},
		{nombre: "S3 no guarda", romper: func(p *piezas) { p.almacen.err = errors.New("sin conexión") }},
	}
	for _, f := range fallas {
		t.Run("si "+f.nombre+", no anota nada y el reintento lo hace todo", func(t *testing.T) {
			p := nuevasPiezas(t)
			f.romper(p)
			if err := p.generar(t, ventaID); err == nil || p.repositorio.llamadas != 0 {
				t.Errorf("Generar() = %v, anotó %d veces; quiere un error sin anotar", err, p.repositorio.llamadas)
			}
		})
	}

	t.Run("si no se puede anotar, vuelve el error", func(t *testing.T) {
		p := nuevasPiezas(t)
		p.repositorio.alAnotar = errors.New("sin conexión")
		if err := p.generar(t, ventaID); err == nil {
			t.Error("Generar() = nil, quiere el error de la base")
		}
	})
}
