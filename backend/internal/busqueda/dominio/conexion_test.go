package dominio_test

import (
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/andr2116d/puriy/backend/internal/busqueda/dominio"
)

func tramo(t *testing.T, salidaID int64, origen, destino, sube, baja string) dominio.Viaje {
	t.Helper()
	return dominio.Viaje{
		SalidaID:       salidaID,
		Sube:           dominio.Parada{Orden: 1, Ciudad: origen, Terminal: "Terminal " + origen, Hora: enLima(t, sube)},
		Baja:           dominio.Parada{Orden: 2, Ciudad: destino, Terminal: "Terminal " + destino, Hora: enLima(t, baja)},
		Servicios:      []dominio.Servicio{{TipoAsiento: "Cama 140°", PrecioCentimos: 5000}},
		AsientosLibres: 10,
	}
}

func ids(conexiones []dominio.Conexion) [][2]int64 {
	var pares [][2]int64
	for _, c := range conexiones {
		pares = append(pares, [2]int64{c.Primero.SalidaID, c.Segundo.SalidaID})
	}
	return pares
}

func TestConexionesConEspera(t *testing.T) {
	llega := tramo(t, 1, "Huaraz", "Lima", "2026-12-09 22:00", "2026-12-10 06:00")
	a645 := tramo(t, 2, "Lima", "Ica", "2026-12-10 06:45", "2026-12-10 11:00")
	a700 := tramo(t, 3, "Lima", "Ica", "2026-12-10 07:00", "2026-12-10 11:15")

	conexiones := dominio.Conexiones([]dominio.Viaje{llega}, []dominio.Viaje{a645, a700})

	if diff := cmp.Diff([][2]int64{{1, 3}}, ids(conexiones)); diff != "" {
		t.Errorf("una llegada a las 06:00 conecta con la de las 07:00 y no con la de las 06:45 (-quiere +obtiene):\n%s", diff)
	}
}

func TestConexionesSoloEnLaMismaCiudad(t *testing.T) {
	llega := tramo(t, 1, "Huaraz", "Lima", "2026-12-09 22:00", "2026-12-10 06:00")
	otraCiudad := tramo(t, 2, "Chimbote", "Ica", "2026-12-10 09:00", "2026-12-10 18:00")

	if conexiones := dominio.Conexiones([]dominio.Viaje{llega}, []dominio.Viaje{otraCiudad}); len(conexiones) != 0 {
		t.Errorf("no hay cambio si el segundo bus sale de otra ciudad, obtuvo %v", ids(conexiones))
	}
}

func TestConexionesTomaLaPrimeraSalidaQueAlcanza(t *testing.T) {
	llega := tramo(t, 1, "Huaraz", "Lima", "2026-12-09 22:00", "2026-12-10 06:00")
	tarde := tramo(t, 2, "Lima", "Ica", "2026-12-10 12:00", "2026-12-10 16:00")
	temprano := tramo(t, 3, "Lima", "Ica", "2026-12-10 08:00", "2026-12-10 12:00")

	conexiones := dominio.Conexiones([]dominio.Viaje{llega}, []dominio.Viaje{tarde, temprano})

	if diff := cmp.Diff([][2]int64{{1, 3}}, ids(conexiones)); diff != "" {
		t.Errorf("ofrece solo el primer bus que alcanza en esa ciudad (-quiere +obtiene):\n%s", diff)
	}
}

func TestConexionDatos(t *testing.T) {
	llega := tramo(t, 1, "Huaraz", "Lima", "2026-12-09 22:00", "2026-12-10 06:00")
	sigue := tramo(t, 2, "Lima", "Ica", "2026-12-10 07:30", "2026-12-10 11:30")
	sigue.Servicios = []dominio.Servicio{{TipoAsiento: "Cama 160°", PrecioCentimos: 4500}}

	conexion := dominio.Conexiones([]dominio.Viaje{llega}, []dominio.Viaje{sigue})[0]

	if conexion.Espera() != 90*time.Minute {
		t.Errorf("espera = %v, quiere 1h30m", conexion.Espera())
	}
	if conexion.Duracion() != 13*time.Hour+30*time.Minute {
		t.Errorf("duración = %v, quiere 13h30m", conexion.Duracion())
	}
	if conexion.PrecioDesde() != 9500 {
		t.Errorf("precio desde = %d, quiere 9500", conexion.PrecioDesde())
	}
}
