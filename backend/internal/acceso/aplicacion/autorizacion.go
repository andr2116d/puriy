package aplicacion

import (
	"context"
	"fmt"

	"github.com/andr2116d/puriy/backend/internal/acceso/dominio"
)

// Verificador revisa un token y dice a quién pertenece. Devuelve dominio.ErrSinSesion si el token
// no sirve; cualquier otro error es un problema para verificarlo, no del token.
type Verificador interface {
	Verificar(ctx context.Context, token string) (dominio.Identidad, error)
}

type Autorizacion struct {
	verificador Verificador
}

func NuevaAutorizacion(verificador Verificador) *Autorizacion {
	return &Autorizacion{verificador: verificador}
}

// Autorizar devuelve la identidad del token si su rol está entre los permitidos. Falla con
// dominio.ErrSinSesion si no hay un token válido y con dominio.ErrSinPermiso si el rol no alcanza.
func (a *Autorizacion) Autorizar(ctx context.Context, token string, permitidos ...dominio.Rol) (dominio.Identidad, error) {
	if token == "" {
		return dominio.Identidad{}, dominio.ErrSinSesion
	}
	identidad, err := a.verificador.Verificar(ctx, token)
	if err != nil {
		return dominio.Identidad{}, fmt.Errorf("verificar token: %w", err)
	}
	if !identidad.Rol.PuedeEntrar(permitidos...) {
		return dominio.Identidad{}, dominio.ErrSinPermiso
	}
	return identidad, nil
}
