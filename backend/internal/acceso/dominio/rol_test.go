package dominio_test

import (
	"testing"

	"github.com/andr2116d/puriy/backend/internal/acceso/dominio"
)

func TestRolDelPersonal(t *testing.T) {
	pruebas := []struct {
		grupos   []string
		quiere   dominio.Rol
		quiereOK bool
	}{
		{grupos: []string{"agente-ventas"}, quiere: dominio.AgenteVentas, quiereOK: true},
		{grupos: []string{"agente-embarque"}, quiere: dominio.AgenteEmbarque, quiereOK: true},
		{grupos: []string{"supervisor"}, quiere: dominio.Supervisor, quiereOK: true},
		{grupos: []string{"administracion"}, quiere: dominio.Administracion, quiereOK: true},
		{grupos: []string{"desconocido", "supervisor"}, quiere: dominio.Supervisor, quiereOK: true},
		{grupos: nil, quiereOK: false},
		{grupos: []string{"pasajero"}, quiereOK: false},
		{grupos: []string{"Supervisor"}, quiereOK: false},
	}
	for _, p := range pruebas {
		rol, ok := dominio.RolDelPersonal(p.grupos)
		if rol != p.quiere || ok != p.quiereOK {
			t.Errorf("RolDelPersonal(%q) = %v, %t, quiere %v, %t", p.grupos, rol, ok, p.quiere, p.quiereOK)
		}
	}
}

func TestRolDelPersonalConVariosRoles(t *testing.T) {
	rol, ok := dominio.RolDelPersonal([]string{"agente-ventas", "administracion", "supervisor"})

	if !ok || rol != dominio.Administracion {
		t.Errorf("RolDelPersonal(varios) = %v, %t, quiere %v, true", rol, ok, dominio.Administracion)
	}
}

func TestRolPuedeEntrar(t *testing.T) {
	pruebas := []struct {
		nombre     string
		rol        dominio.Rol
		permitidos []dominio.Rol
		quiere     bool
	}{
		{nombre: "rol permitido", rol: dominio.AgenteVentas, permitidos: []dominio.Rol{dominio.AgenteVentas}, quiere: true},
		{nombre: "pasajero en zona del personal", rol: dominio.Pasajero, permitidos: []dominio.Rol{dominio.AgenteVentas}},
		{nombre: "uno de varios permitidos", rol: dominio.Supervisor, permitidos: []dominio.Rol{dominio.Administracion, dominio.Supervisor}, quiere: true},
		{nombre: "sin roles permitidos", rol: dominio.Administracion, permitidos: nil},
		{nombre: "rol sin valor", rol: dominio.Rol(0), permitidos: []dominio.Rol{dominio.Rol(0)}},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			if obtenido := p.rol.PuedeEntrar(p.permitidos...); obtenido != p.quiere {
				t.Errorf("%v.PuedeEntrar(%v) = %t, quiere %t", p.rol, p.permitidos, obtenido, p.quiere)
			}
		})
	}
}
