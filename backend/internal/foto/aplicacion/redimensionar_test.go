package aplicacion_test

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"maps"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/andr2116d/puriy/backend/internal/foto/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/foto/dominio"
)

type objeto struct {
	contenido     []byte
	tipoContenido string
}

type almacenEnMemoria struct {
	objetos    map[string]objeto
	lecturas   int
	errGuardar error
}

var errNoExiste = errors.New("la clave no existe")

func (a *almacenEnMemoria) Leer(_ context.Context, clave string) ([]byte, error) {
	a.lecturas++
	o, ok := a.objetos[clave]
	if !ok {
		return nil, errNoExiste
	}
	return o.contenido, nil
}

func (a *almacenEnMemoria) Guardar(_ context.Context, clave string, contenido []byte, tipoContenido string) error {
	if a.errGuardar != nil {
		return a.errGuardar
	}
	a.objetos[clave] = objeto{contenido: contenido, tipoContenido: tipoContenido}
	return nil
}

func nuevoAlmacen(t *testing.T, clave string, contenido []byte) *almacenEnMemoria {
	t.Helper()
	return &almacenEnMemoria{objetos: map[string]objeto{clave: {contenido: contenido}}}
}

func foto(t *testing.T, ancho, alto int, codificar func(*bytes.Buffer, image.Image) error) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, ancho, alto))
	for y := range alto {
		for x := range ancho {
			img.Set(x, y, color.RGBA{R: 30, G: 120, B: 200, A: 255})
		}
	}
	var b bytes.Buffer
	if err := codificar(&b, img); err != nil {
		t.Fatalf("codificar la foto de prueba: %v", err)
	}
	return b.Bytes()
}

func enPNG(b *bytes.Buffer, img image.Image) error { return png.Encode(b, img) }

func enJPEG(b *bytes.Buffer, img image.Image) error { return jpeg.Encode(b, img, nil) }

// cabeceraPNG arma solo el inicio de un PNG que dice medir ancho por alto, sin los puntos, para
// probar una foto enorme sin crearla de verdad.
func cabeceraPNG(ancho, alto uint32) []byte {
	datos := make([]byte, 13)
	binary.BigEndian.PutUint32(datos[0:], ancho)
	binary.BigEndian.PutUint32(datos[4:], alto)
	datos[8], datos[9] = 8, 2
	bloque := append([]byte("IHDR"), datos...)
	var b bytes.Buffer
	b.WriteString("\x89PNG\r\n\x1a\n")
	b.Write(binary.BigEndian.AppendUint32(nil, uint32(len(datos))))
	b.Write(bloque)
	b.Write(binary.BigEndian.AppendUint32(nil, crc32.ChecksumIEEE(bloque)))
	return b.Bytes()
}

func medidas(t *testing.T, a *almacenEnMemoria, clave string) (string, image.Point) {
	t.Helper()
	o, ok := a.objetos[clave]
	if !ok {
		t.Fatalf("no se guardó %s", clave)
	}
	config, formato, err := image.DecodeConfig(bytes.NewReader(o.contenido))
	if err != nil {
		t.Fatalf("leer %s: %v", clave, err)
	}
	if o.tipoContenido != "image/jpeg" {
		t.Errorf("%s se guardó como %q, quiere image/jpeg", clave, o.tipoContenido)
	}
	return formato, image.Pt(config.Width, config.Height)
}

func TestRedimensionar(t *testing.T) {
	pruebas := []struct {
		nombre               string
		original             []byte
		quiere400, quiere800 image.Point
	}{
		{nombre: "foto PNG", original: foto(t, 1600, 1200, enPNG), quiere400: image.Pt(400, 300), quiere800: image.Pt(800, 600)},
		{nombre: "foto JPEG", original: foto(t, 1000, 500, enJPEG), quiere400: image.Pt(400, 200), quiere800: image.Pt(800, 400)},
		{nombre: "foto más chica que los dos tamaños", original: foto(t, 300, 200, enPNG), quiere400: image.Pt(300, 200), quiere800: image.Pt(300, 200)},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			almacen := nuevoAlmacen(t, "originales/buses/ABC-123/frente.png", p.original)

			if err := aplicacion.NuevoRedimensionador(almacen).Redimensionar(t.Context(), "originales/buses/ABC-123/frente.png"); err != nil {
				t.Fatalf("Redimensionar() = %v", err)
			}

			for clave, quiere := range map[string]image.Point{"fotos/400/buses/ABC-123/frente.jpg": p.quiere400, "fotos/800/buses/ABC-123/frente.jpg": p.quiere800} {
				formato, obtenido := medidas(t, almacen, clave)
				if formato != "jpeg" || obtenido != quiere {
					t.Errorf("%s = %s de %v, quiere jpeg de %v", clave, formato, obtenido, quiere)
				}
			}
		})
	}
}

func TestRedimensionarDosVecesDaLoMismo(t *testing.T) {
	almacen := nuevoAlmacen(t, "originales/frente.png", foto(t, 1600, 1200, enPNG))
	redimensionador := aplicacion.NuevoRedimensionador(almacen)

	if err := redimensionador.Redimensionar(t.Context(), "originales/frente.png"); err != nil {
		t.Fatalf("primera vez: %v", err)
	}
	primera := maps.Clone(almacen.objetos)
	if err := redimensionador.Redimensionar(t.Context(), "originales/frente.png"); err != nil {
		t.Fatalf("segunda vez: %v", err)
	}

	if diff := cmp.Diff(primera, almacen.objetos, cmp.AllowUnexported(objeto{})); diff != "" {
		t.Errorf("el mismo evento dos veces dejó fotos distintas (-primera +segunda):\n%s", diff)
	}
}

func TestRedimensionarNoGuardaNadaSiLaFotoNoSirve(t *testing.T) {
	pruebas := []struct {
		nombre        string
		clave         string
		contenido     []byte
		quiereErr     error
		quiereLectura bool
	}{
		{nombre: "un tamaño ya creado", clave: "fotos/400/frente.jpg", contenido: foto(t, 10, 10, enJPEG), quiereErr: dominio.ErrNoEsOriginal},
		{nombre: "un archivo que no es foto", clave: "originales/frente.png", contenido: []byte("no soy una foto"), quiereErr: dominio.ErrFormatoNoSoportado, quiereLectura: true},
		{nombre: "un PNG cortado", clave: "originales/frente.png", contenido: foto(t, 50, 50, enPNG)[:60], quiereErr: dominio.ErrFormatoNoSoportado, quiereLectura: true},
		{nombre: "una foto vacía", clave: "originales/frente.png", contenido: nil, quiereErr: dominio.ErrFormatoNoSoportado, quiereLectura: true},
		{nombre: "una foto de 100 000 x 100 000", clave: "originales/frente.png", contenido: cabeceraPNG(100_000, 100_000), quiereErr: dominio.ErrFotoDemasiadoGrande, quiereLectura: true},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			almacen := nuevoAlmacen(t, p.clave, p.contenido)

			err := aplicacion.NuevoRedimensionador(almacen).Redimensionar(t.Context(), p.clave)

			if !errors.Is(err, p.quiereErr) {
				t.Errorf("Redimensionar(%q) = %v, quiere %v", p.clave, err, p.quiereErr)
			}
			if len(almacen.objetos) != 1 {
				t.Errorf("Redimensionar(%q) guardó %d objetos, quiere ninguno nuevo", p.clave, len(almacen.objetos)-1)
			}
			if (almacen.lecturas > 0) != p.quiereLectura {
				t.Errorf("Redimensionar(%q) leyó %d veces el almacén, quiere lectura = %v", p.clave, almacen.lecturas, p.quiereLectura)
			}
		})
	}
}

func TestRedimensionarDevuelveLasFallasDelAlmacen(t *testing.T) {
	errCaido := errors.New("S3 no responde")
	pruebas := []struct {
		nombre    string
		almacen   *almacenEnMemoria
		quiereErr error
	}{
		{nombre: "la foto no existe", almacen: &almacenEnMemoria{objetos: map[string]objeto{}}, quiereErr: errNoExiste},
		{nombre: "no se puede guardar", almacen: &almacenEnMemoria{objetos: map[string]objeto{"originales/frente.png": {contenido: foto(t, 900, 600, enPNG)}}, errGuardar: errCaido}, quiereErr: errCaido},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			err := aplicacion.NuevoRedimensionador(p.almacen).Redimensionar(t.Context(), "originales/frente.png")
			if !errors.Is(err, p.quiereErr) {
				t.Errorf("Redimensionar() = %v, quiere %v", err, p.quiereErr)
			}
		})
	}
}
