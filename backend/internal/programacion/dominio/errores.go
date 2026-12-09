package dominio

import "errors"

var (
	ErrNoExiste        = errors.New("no existe")
	ErrSalidaCancelada = errors.New("la salida está cancelada")
	ErrBusOcupado      = errors.New("el bus ya tiene otra salida a esa hora")
)
