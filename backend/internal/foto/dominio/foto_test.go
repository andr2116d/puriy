package dominio_test

import (
	"errors"
	"image"
	"image/color"
	"testing"

	"github.com/andr2116d/puriy/backend/internal/foto/dominio"
)

func TestClaveDeTamanio(t *testing.T) {
	pruebas := []struct {
		nombre    string
		original  string
		ancho     int
		quiere    string
		quiereErr error
	}{
		{nombre: "foto de un bus", original: "originales/buses/ABC-123/frente.png", ancho: 400, quiere: "fotos/400/buses/ABC-123/frente.jpg"},
		{nombre: "otro tamaño", original: "originales/buses/ABC-123/frente.jpeg", ancho: 800, quiere: "fotos/800/buses/ABC-123/frente.jpg"},
		{nombre: "sin extensión", original: "originales/frente", ancho: 400, quiere: "fotos/400/frente.jpg"},
		{nombre: "un tamaño ya creado", original: "fotos/400/frente.jpg", ancho: 400, quiereErr: dominio.ErrNoEsOriginal},
		{nombre: "solo la carpeta", original: "originales/", ancho: 400, quiereErr: dominio.ErrNoEsOriginal},
		{nombre: "una subcarpeta vacía", original: "originales/buses/", ancho: 400, quiereErr: dominio.ErrNoEsOriginal},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			obtenido, err := dominio.ClaveDeTamanio(p.original, p.ancho)
			if !errors.Is(err, p.quiereErr) {
				t.Fatalf("ClaveDeTamanio(%q, %d) error = %v, quiere %v", p.original, p.ancho, err, p.quiereErr)
			}
			if obtenido != p.quiere {
				t.Errorf("ClaveDeTamanio(%q, %d) = %q, quiere %q", p.original, p.ancho, obtenido, p.quiere)
			}
		})
	}
}

func TestAnchos(t *testing.T) {
	anchos := dominio.Anchos()
	if len(anchos) != 2 || anchos[0] != 400 || anchos[1] != 800 {
		t.Errorf("Anchos() = %v, quiere [400 800]", anchos)
	}

	anchos[0] = 1
	if dominio.Anchos()[0] != 400 {
		t.Error("Anchos() devolvió una lista que se puede cambiar desde afuera")
	}
}

func uniforme(ancho, alto int, c color.Color) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, ancho, alto))
	for y := range alto {
		for x := range ancho {
			img.Set(x, y, c)
		}
	}
	return img
}

func TestReducir(t *testing.T) {
	pruebas := []struct {
		nombre                  string
		ancho, alto             int
		anchoPedido             int
		quiereAncho, quiereAlto int
	}{
		{nombre: "foto horizontal", ancho: 1600, alto: 1200, anchoPedido: 400, quiereAncho: 400, quiereAlto: 300},
		{nombre: "foto vertical", ancho: 900, alto: 1600, anchoPedido: 450, quiereAncho: 450, quiereAlto: 800},
		{nombre: "más chica que el tamaño no se agranda", ancho: 300, alto: 200, anchoPedido: 400, quiereAncho: 300, quiereAlto: 200},
		{nombre: "igual al tamaño", ancho: 400, alto: 300, anchoPedido: 400, quiereAncho: 400, quiereAlto: 300},
		{nombre: "una franja de 1 px de alto", ancho: 1000, alto: 1, anchoPedido: 400, quiereAncho: 400, quiereAlto: 1},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			obtenido := dominio.Reducir(uniforme(p.ancho, p.alto, color.White), p.anchoPedido).Bounds()
			if obtenido.Dx() != p.quiereAncho || obtenido.Dy() != p.quiereAlto {
				t.Errorf("Reducir(%dx%d, %d) = %dx%d, quiere %dx%d", p.ancho, p.alto, p.anchoPedido, obtenido.Dx(), obtenido.Dy(), p.quiereAncho, p.quiereAlto)
			}
		})
	}
}

func TestReducirConservaElColor(t *testing.T) {
	rojo := color.RGBA{R: 200, G: 10, B: 30, A: 255}

	obtenido := dominio.Reducir(uniforme(800, 600, rojo), 400)

	r, g, b, a := obtenido.At(123, 45).RGBA()
	if uint8(r>>8) != rojo.R || uint8(g>>8) != rojo.G || uint8(b>>8) != rojo.B || uint8(a>>8) != rojo.A {
		t.Errorf("Reducir() cambió el color: %v, quiere %v", obtenido.At(123, 45), rojo)
	}
}

func TestReducirPromediaLosPuntos(t *testing.T) {
	tablero := image.NewGray(image.Rect(0, 0, 2, 2))
	tablero.SetGray(0, 0, color.Gray{Y: 255})
	tablero.SetGray(1, 1, color.Gray{Y: 255})

	obtenido := dominio.Reducir(tablero, 1)

	r, _, _, _ := obtenido.At(0, 0).RGBA()
	if gris := uint8(r >> 8); gris < 126 || gris > 129 {
		t.Errorf("Reducir() de un tablero blanco y negro = gris %d, quiere cerca de 127", gris)
	}
}

func TestRevisarMedidas(t *testing.T) {
	pruebas := []struct {
		nombre      string
		ancho, alto int
		quiereErr   error
	}{
		{nombre: "foto común", ancho: 4000, alto: 3000},
		{nombre: "justo en el límite", ancho: 8000, alto: 5000},
		{nombre: "un punto más del límite", ancho: 40_000_001, alto: 1, quiereErr: dominio.ErrFotoDemasiadoGrande},
		{nombre: "sin puntos", ancho: 0, alto: 100, quiereErr: dominio.ErrFormatoNoSoportado},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			if err := dominio.RevisarMedidas(p.ancho, p.alto); !errors.Is(err, p.quiereErr) {
				t.Errorf("RevisarMedidas(%d, %d) = %v, quiere %v", p.ancho, p.alto, err, p.quiereErr)
			}
		})
	}
}

func TestClaveOriginal(t *testing.T) {
	pruebas := []struct {
		nombre string
		tipo   string
		quiere string
		error  error
	}{
		{nombre: "JPEG", tipo: "image/jpeg", quiere: "originales/buses/7/frente.jpg"},
		{nombre: "PNG", tipo: "image/png", quiere: "originales/buses/7/frente.png"},
		{nombre: "otro formato", tipo: "image/gif", error: dominio.ErrFormatoNoSoportado},
		{nombre: "sin tipo", tipo: "", error: dominio.ErrFormatoNoSoportado},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			clave, err := dominio.ClaveOriginal("buses/7", "frente", p.tipo)
			if !errors.Is(err, p.error) || clave != p.quiere {
				t.Errorf("ClaveOriginal(buses/7, frente, %q) = (%q, %v), quiere (%q, %v)", p.tipo, clave, err, p.quiere, p.error)
			}
		})
	}

	t.Run("su tamaño publicado sale de la misma clave", func(t *testing.T) {
		clave, err := dominio.ClaveOriginal("buses/7", "frente", "image/png")
		if err != nil {
			t.Fatalf("ClaveOriginal() = %v, quiere nil", err)
		}
		if tamanio, err := dominio.ClaveDeTamanio(clave, 400); err != nil || tamanio != "fotos/400/buses/7/frente.jpg" {
			t.Errorf("ClaveDeTamanio(%q, 400) = (%q, %v), quiere (fotos/400/buses/7/frente.jpg, nil)", clave, tamanio, err)
		}
	})
}
