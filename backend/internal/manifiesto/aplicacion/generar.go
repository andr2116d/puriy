package aplicacion

import (
	"context"
	"fmt"

	manifiesto "github.com/andr2116d/puriy/backend/internal/manifiesto/dominio"
	"github.com/andr2116d/puriy/backend/internal/manifiesto/impreso"
)

// Constructor de manifiestos: lo cumple el Armador.
type Constructor interface {
	Armar(ctx context.Context, salidaID int64) (manifiesto.Manifiesto, error)
}

type Almacen interface {
	Guardar(ctx context.Context, clave string, contenido []byte, tipoContenido string) error
}

type Generador struct {
	constructor Constructor
	almacen     Almacen
}

func NuevoGenerador(constructor Constructor, almacen Almacen) *Generador {
	return &Generador{constructor: constructor, almacen: almacen}
}

// Generar arma el manifiesto de la salida, lo imprime y lo guarda. La clave es siempre la misma
// para la salida, así un reintento reemplaza el archivo y no deja copias. Si algo falla devuelve el
// error: quien lo invoca lo reintenta y nunca queda un manifiesto incompleto.
func (g *Generador) Generar(ctx context.Context, salidaID int64) error {
	armado, err := g.constructor.Armar(ctx, salidaID)
	if err != nil {
		return fmt.Errorf("armar el manifiesto de la salida %d: %w", salidaID, err)
	}
	clave := fmt.Sprintf("salidas/%d/manifiesto.pdf", salidaID)
	if err := g.almacen.Guardar(ctx, clave, impreso.PDF(armado), "application/pdf"); err != nil {
		return fmt.Errorf("guardar el manifiesto de la salida %d: %w", salidaID, err)
	}
	return nil
}
