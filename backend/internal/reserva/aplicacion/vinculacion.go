package aplicacion

import (
	"context"
	"fmt"

	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

type Vinculos interface {
	// PasarALaCuenta deja en la cuenta las ventas hechas sin cuenta con esas huellas y dice cuántas
	// pasaron. Repetirlo no cambia nada, porque esas ventas ya no son de un navegador.
	PasarALaCuenta(ctx context.Context, titular string, huellaCorreo, huellaDocumento []byte) (int, error)
}

// Vinculacion pasa a una cuenta nueva las compras que su dueño hizo antes sin cuenta.
type Vinculacion struct {
	vinculos Vinculos
	huellas  Huellas
}

func NuevaVinculacion(vinculos Vinculos, huellas Huellas) *Vinculacion {
	return &Vinculacion{vinculos: vinculos, huellas: huellas}
}

func (v *Vinculacion) Vincular(ctx context.Context, cuenta dominio.CuentaConfirmada) (int, error) {
	cuenta = cuenta.Normalizada()
	if !cuenta.Completa() {
		return 0, dominio.ErrCuentaIncompleta
	}
	correo, err := huellaDeCorreo(ctx, v.huellas, cuenta.Correo)
	if err != nil {
		return 0, fmt.Errorf("calcular la huella del correo: %w", err)
	}
	documento, err := huellaDeDocumento(ctx, v.huellas, cuenta.TipoDocumento, cuenta.NumeroDocumento)
	if err != nil {
		return 0, fmt.Errorf("calcular la huella del documento: %w", err)
	}
	return v.vinculos.PasarALaCuenta(ctx, dominio.TitularDeCuenta(cuenta.UsuarioID), correo, documento)
}
