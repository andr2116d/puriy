package aplicacion

import (
	"context"
	"fmt"

	fotodominio "github.com/andr2116d/puriy/backend/internal/foto/dominio"
)

// Firmador da un enlace que deja subir un solo archivo de ese tipo a esa clave, por unos minutos.
type Firmador interface {
	FirmarSubida(ctx context.Context, clave, tipoContenido string) (string, error)
}

type Subida struct {
	URL   string
	Clave string
}

// Fotos deja subir las fotos de los buses directo al bucket, sin que pasen por la API.
type Fotos struct {
	base     Base
	firmador Firmador
	nombre   func() string
}

// NuevasFotos recibe de dónde sacar el nombre de cada foto nueva, que debe ser difícil de adivinar.
func NuevasFotos(base Base, firmador Firmador, nombre func() string) *Fotos {
	return &Fotos{base: base, firmador: firmador, nombre: nombre}
}

// PedirSubida registra la foto del bus y devuelve el enlace para subir su original. Falla con
// ErrFormatoNoSoportado si no es JPEG ni PNG y con dominio.ErrNoExiste si el bus no existe.
func (f *Fotos) PedirSubida(ctx context.Context, quien string, busID int64, tipoContenido string) (Subida, error) {
	clave, err := fotodominio.ClaveOriginal(fmt.Sprintf("buses/%d", busID), f.nombre(), tipoContenido)
	if err != nil {
		return Subida{}, err
	}
	url, err := f.firmador.FirmarSubida(ctx, clave, tipoContenido)
	if err != nil {
		return Subida{}, fmt.Errorf("firmar la subida de %s: %w", clave, err)
	}
	err = f.base.EnTransaccion(ctx, func(tx Transaccion) error {
		if err := tx.GuardarFoto(ctx, busID, clave); err != nil {
			return fmt.Errorf("guardar la foto del bus %d: %w", busID, err)
		}
		return tx.RegistrarCambio(ctx, Cambio{Entidad: "bus", EntidadID: busID, Accion: "agregar_foto", HechoPor: quien, Detalle: map[string]any{"clave": clave}})
	})
	if err != nil {
		return Subida{}, err
	}
	return Subida{URL: url, Clave: clave}, nil
}
