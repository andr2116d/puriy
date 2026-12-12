package aplicacion

import (
	"bytes"
	"context"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io"

	"github.com/andr2116d/puriy/backend/internal/foto/dominio"
)

const calidadJPEG = 85

// Almacen guarda las fotos por su clave, como un bucket de S3.
type Almacen interface {
	Leer(ctx context.Context, clave string) ([]byte, error)
	Guardar(ctx context.Context, clave string, contenido []byte, tipoContenido string) error
}

type Redimensionador struct {
	almacen Almacen
}

func NuevoRedimensionador(almacen Almacen) *Redimensionador {
	return &Redimensionador{almacen: almacen}
}

type formato struct {
	firma              []byte
	decodificar        func(io.Reader) (image.Image, error)
	decodificarMedidas func(io.Reader) (image.Config, error)
}

func formatos() []formato {
	return []formato{
		{firma: []byte{0xFF, 0xD8, 0xFF}, decodificar: jpeg.Decode, decodificarMedidas: jpeg.DecodeConfig},
		{firma: []byte("\x89PNG\r\n\x1a\n"), decodificar: png.Decode, decodificarMedidas: png.DecodeConfig},
	}
}

// Redimensionar guarda la foto original de clave en cada ancho publicado, siempre en JPEG. Con la
// misma foto deja siempre las mismas copias, así un evento repetido no cambia nada. Falla con
// dominio.ErrNoEsOriginal, ErrFormatoNoSoportado o ErrFotoDemasiadoGrande cuando reintentar no
// cambiaría el resultado.
func (r *Redimensionador) Redimensionar(ctx context.Context, clave string) error {
	anchos := dominio.Anchos()
	destinos := make([]string, len(anchos))
	for i, ancho := range anchos {
		destino, err := dominio.ClaveDeTamanio(clave, ancho)
		if err != nil {
			return fmt.Errorf("redimensionar %s: %w", clave, err)
		}
		destinos[i] = destino
	}

	contenido, err := r.almacen.Leer(ctx, clave)
	if err != nil {
		return fmt.Errorf("leer la foto %s: %w", clave, err)
	}
	img, err := abrir(contenido)
	if err != nil {
		return fmt.Errorf("abrir la foto %s: %w", clave, err)
	}

	for i, ancho := range anchos {
		var reducida bytes.Buffer
		if err := jpeg.Encode(&reducida, dominio.Reducir(img, ancho), &jpeg.Options{Quality: calidadJPEG}); err != nil {
			return fmt.Errorf("comprimir la foto %s en %d px: %w", clave, ancho, err)
		}
		if err := r.almacen.Guardar(ctx, destinos[i], reducida.Bytes(), "image/jpeg"); err != nil {
			return fmt.Errorf("guardar %s: %w", destinos[i], err)
		}
	}
	return nil
}

func abrir(contenido []byte) (image.Image, error) {
	for _, f := range formatos() {
		if !bytes.HasPrefix(contenido, f.firma) {
			continue
		}
		config, err := f.decodificarMedidas(bytes.NewReader(contenido))
		if err != nil {
			return nil, fmt.Errorf("%w: %v", dominio.ErrFormatoNoSoportado, err)
		}
		if err := dominio.RevisarMedidas(config.Width, config.Height); err != nil {
			return nil, err
		}
		img, err := f.decodificar(bytes.NewReader(contenido))
		if err != nil {
			return nil, fmt.Errorf("%w: %v", dominio.ErrFormatoNoSoportado, err)
		}
		return img, nil
	}
	return nil, dominio.ErrFormatoNoSoportado
}
