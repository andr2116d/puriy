package dominio

import (
	"errors"
	"fmt"
	"image"
	"image/draw"
	"path"
	"strings"
)

var (
	ErrNoEsOriginal        = errors.New("la foto no está en la carpeta de originales")
	ErrFormatoNoSoportado  = errors.New("la foto no es JPEG ni PNG")
	ErrFotoDemasiadoGrande = errors.New("la foto tiene demasiados puntos")
)

const (
	prefijoOriginales = "originales/"
	prefijoPublico    = "fotos/"
	// Una foto de 40 megapíxeles ya ocupa 160 MB sin comprimir; con más, la función se queda sin
	// memoria antes de terminar.
	maxPixeles = 40_000_000
)

// Anchos devuelve los anchos en píxeles en que se publica cada foto.
func Anchos() []int {
	return []int{400, 800}
}

// ClaveDeTamanio dice dónde se guarda una foto original reducida a un ancho. Falla con
// ErrNoEsOriginal si la clave no es de una foto dentro de originales/.
func ClaveDeTamanio(original string, ancho int) (string, error) {
	ruta, ok := strings.CutPrefix(original, prefijoOriginales)
	if !ok || ruta == "" || strings.HasSuffix(ruta, "/") {
		return "", ErrNoEsOriginal
	}
	return fmt.Sprintf("%s%d/%s.jpg", prefijoPublico, ancho, strings.TrimSuffix(ruta, path.Ext(ruta))), nil
}

// ClaveOriginal dice dónde se sube una foto nueva dentro de originales/, con la extensión de su
// tipo. Falla con ErrFormatoNoSoportado si no es JPEG ni PNG.
func ClaveOriginal(carpeta, nombre, tipoContenido string) (string, error) {
	extensiones := map[string]string{"image/jpeg": "jpg", "image/png": "png"}
	extension, ok := extensiones[tipoContenido]
	if !ok {
		return "", fmt.Errorf("%w: %q", ErrFormatoNoSoportado, tipoContenido)
	}
	return fmt.Sprintf("%s%s/%s.%s", prefijoOriginales, carpeta, nombre, extension), nil
}

// RevisarMedidas falla antes de abrir una foto que no se puede reducir sin agotar la memoria.
func RevisarMedidas(ancho, alto int) error {
	if ancho <= 0 || alto <= 0 {
		return ErrFormatoNoSoportado
	}
	if ancho > maxPixeles/alto {
		return ErrFotoDemasiadoGrande
	}
	return nil
}

// Reducir achica la foto al ancho pedido y conserva su proporción. Cada punto nuevo es el promedio
// de los puntos que cubre, así la foto no se ve granulada. Una foto más angosta no se agranda.
func Reducir(img image.Image, ancho int) image.Image {
	origen := enRGBA(img)
	anchoOrigen, altoOrigen := origen.Bounds().Dx(), origen.Bounds().Dy()
	if anchoOrigen <= ancho {
		return origen
	}
	alto := max(altoOrigen*ancho/anchoOrigen, 1)

	destino := image.NewRGBA(image.Rect(0, 0, ancho, alto))
	for y := range alto {
		y0, y1 := y*altoOrigen/alto, max((y+1)*altoOrigen/alto, y*altoOrigen/alto+1)
		for x := range ancho {
			x0, x1 := x*anchoOrigen/ancho, max((x+1)*anchoOrigen/ancho, x*anchoOrigen/ancho+1)
			var suma [4]int
			for yo := y0; yo < y1; yo++ {
				fila := origen.Pix[yo*origen.Stride:]
				for xo := x0; xo < x1; xo++ {
					for canal := range 4 {
						suma[canal] += int(fila[xo*4+canal])
					}
				}
			}
			puntos := (y1 - y0) * (x1 - x0)
			i := y*destino.Stride + x*4
			for canal := range 4 {
				destino.Pix[i+canal] = uint8((suma[canal] + puntos/2) / puntos)
			}
		}
	}
	return destino
}

func enRGBA(img image.Image) *image.RGBA {
	limites := img.Bounds()
	rgba := image.NewRGBA(image.Rect(0, 0, limites.Dx(), limites.Dy()))
	draw.Draw(rgba, rgba.Bounds(), img, limites.Min, draw.Src)
	return rgba
}
