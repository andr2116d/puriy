package aplicacion_test

import (
	"context"
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/andr2116d/puriy/backend/internal/acceso/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/acceso/dominio"
)

type verificadorEnMemoria struct {
	identidades map[string]dominio.Identidad
	err         error
}

func (v verificadorEnMemoria) Verificar(_ context.Context, token string) (dominio.Identidad, error) {
	if v.err != nil {
		return dominio.Identidad{}, v.err
	}
	identidad, ok := v.identidades[token]
	if !ok {
		return dominio.Identidad{}, dominio.ErrSinSesion
	}
	return identidad, nil
}

var (
	pasajera  = dominio.Identidad{UsuarioID: "pasajera-1", Rol: dominio.Pasajero}
	vendedora = dominio.Identidad{UsuarioID: "vendedora-1", Rol: dominio.AgenteVentas}
)

func nuevaAutorizacion() *aplicacion.Autorizacion {
	return aplicacion.NuevaAutorizacion(verificadorEnMemoria{identidades: map[string]dominio.Identidad{
		"token-pasajera":  pasajera,
		"token-vendedora": vendedora,
	}})
}

func TestAutorizar(t *testing.T) {
	pruebas := []struct {
		nombre     string
		token      string
		permitidos []dominio.Rol
		quiere     dominio.Identidad
		quiereErr  error
	}{
		{nombre: "rol permitido", token: "token-vendedora", permitidos: []dominio.Rol{dominio.AgenteVentas}, quiere: vendedora},
		{nombre: "pasajera en la venta en terminal", token: "token-pasajera", permitidos: []dominio.Rol{dominio.AgenteVentas}, quiereErr: dominio.ErrSinPermiso},
		{nombre: "cualquier rol con sesión", token: "token-pasajera", permitidos: dominio.TodosLosRoles(), quiere: pasajera},
		{nombre: "sin token", token: "", permitidos: dominio.TodosLosRoles(), quiereErr: dominio.ErrSinSesion},
		{nombre: "token que no reconoce el verificador", token: "token-falso", permitidos: dominio.TodosLosRoles(), quiereErr: dominio.ErrSinSesion},
		{nombre: "sin roles permitidos", token: "token-vendedora", permitidos: nil, quiereErr: dominio.ErrSinPermiso},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			obtenido, err := nuevaAutorizacion().Autorizar(t.Context(), p.token, p.permitidos...)

			if !errors.Is(err, p.quiereErr) {
				t.Fatalf("Autorizar(%q) error = %v, quiere %v", p.token, err, p.quiereErr)
			}
			if diff := cmp.Diff(p.quiere, obtenido); diff != "" {
				t.Errorf("Autorizar(%q) (-quiere +obtenido):\n%s", p.token, diff)
			}
		})
	}
}

func TestAutorizarSinLlaves(t *testing.T) {
	sinLlaves := errors.New("llaves no disponibles")
	autorizacion := aplicacion.NuevaAutorizacion(verificadorEnMemoria{err: sinLlaves})

	_, err := autorizacion.Autorizar(t.Context(), "token-pasajera", dominio.TodosLosRoles()...)

	if !errors.Is(err, sinLlaves) || errors.Is(err, dominio.ErrSinSesion) {
		t.Errorf("Autorizar() error = %v, quiere %v sin confundirlo con una sesión inválida", err, sinLlaves)
	}
}
