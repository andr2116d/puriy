package dominio

import "slices"

// Rol es lo que una persona puede hacer en Puriy. El valor cero no es un rol válido.
type Rol int

const (
	Pasajero Rol = iota + 1
	AgenteVentas
	AgenteEmbarque
	Supervisor
	Administracion
)

// Ordenados de menor a mayor alcance: si alguien del personal está en varios grupos, vale el último.
var gruposDelPersonal = []struct {
	nombre string
	rol    Rol
}{
	{nombre: "agente-ventas", rol: AgenteVentas},
	{nombre: "agente-embarque", rol: AgenteEmbarque},
	{nombre: "supervisor", rol: Supervisor},
	{nombre: "administracion", rol: Administracion},
}

// RolDelPersonal devuelve el rol que dan los grupos de Cognito de alguien del personal, o false si
// ninguno de sus grupos es un rol conocido.
func RolDelPersonal(grupos []string) (Rol, bool) {
	var rol Rol
	for _, g := range gruposDelPersonal {
		if slices.Contains(grupos, g.nombre) {
			rol = g.rol
		}
	}
	return rol, rol != 0
}

func (r Rol) PuedeEntrar(permitidos ...Rol) bool {
	return r != 0 && slices.Contains(permitidos, r)
}

func (r Rol) String() string {
	switch r {
	case Pasajero:
		return "pasajero"
	case AgenteVentas:
		return "agente-ventas"
	case AgenteEmbarque:
		return "agente-embarque"
	case Supervisor:
		return "supervisor"
	case Administracion:
		return "administracion"
	}
	return "sin-rol"
}
