package dominio

import "errors"

var (
	ErrSinSesion  = errors.New("sin sesión válida")
	ErrSinPermiso = errors.New("sin permiso")
)

// Identidad es quién hace el pedido, tal como lo dice un token ya verificado.
type Identidad struct {
	UsuarioID string
	Rol       Rol
}

func TodosLosRoles() []Rol {
	return []Rol{Pasajero, AgenteVentas, AgenteEmbarque, Supervisor, Administracion}
}
