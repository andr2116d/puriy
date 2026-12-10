package postgres_test

import (
	"errors"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/andr2116d/puriy/backend/internal/busqueda/dominio"
	"github.com/andr2116d/puriy/backend/internal/busqueda/postgres"
)

func vender(t *testing.T, ruta norte, salida int64, asiento, origen, destino int) {
	t.Helper()
	ejecutar(t, ruta.pool, "INSERT INTO asientos_vendidos (salida_id, asiento, origen, destino) VALUES ($1, $2, $3, $4)",
		salida, asiento, origen, destino)
}

func TestDetalleDelTramo(t *testing.T) {
	ruta := rutaDelNorte(t)
	ejecutar(t, ruta.pool, "UPDATE buses SET comodidades = '{wifi,baño}' WHERE id = $1", ruta.bus)
	salida := ruta.salida(t, enLima(t, "2026-12-10 20:00"))
	// Las cuatro camas de 140° están vendidas de Lima a Piura, que cruza Trujillo - Chiclayo.
	for asiento := 13; asiento <= 16; asiento++ {
		vender(t, ruta, salida, asiento, 1, 4)
	}
	vender(t, ruta, salida, 1, 3, 5) // Chiclayo - Tumbes: empieza donde el pasajero baja.
	vender(t, ruta, salida, 2, 1, 2) // Lima - Trujillo: termina donde el pasajero sube.
	vender(t, ruta, salida, 3, 1, 3) // Lima - Chiclayo: ocupa todo el tramo.
	repositorio := postgres.NuevoRepositorio(ruta.pool)

	detalle, err := repositorio.Detalle(t.Context(), salida, 2, 3)
	if err != nil {
		t.Fatalf("Detalle() = %v", err)
	}

	quiere := dominio.DetalleViaje{
		SalidaID:    salida,
		Sube:        dominio.Parada{Orden: 2, Ciudad: "Trujillo", Terminal: "Terminal Trujillo", Hora: enLima(t, "2026-12-11 05:00")},
		Baja:        dominio.Parada{Orden: 3, Ciudad: "Chiclayo", Terminal: "Terminal Chiclayo", Hora: enLima(t, "2026-12-11 09:00")},
		Comodidades: []string{"wifi", "baño"},
		Servicios: []dominio.ServicioDelViaje{
			{TipoAsiento: "Cama 140°", Pisos: []int{2}, PrecioCentimos: 3400, AsientosLibres: 0},
			{TipoAsiento: "Cama 160°", Pisos: []int{1}, PrecioCentimos: 4300, AsientosLibres: 11},
		},
	}
	if diff := cmp.Diff(quiere, detalle, cmp.Comparer(time.Time.Equal)); diff != "" {
		t.Errorf("Detalle(%d, 2, 3) (-quiere +obtenido):\n%s", salida, diff)
	}
}

func TestDetalleConLaTerminalQueCambioLaSalida(t *testing.T) {
	ruta := rutaDelNorte(t)
	salida := ruta.salida(t, enLima(t, "2026-12-10 20:00"))
	ejecutar(t, ruta.pool, "INSERT INTO terminales_de_salida (salida_id, orden, terminal_id) VALUES ($1, 1, $2)", salida, ruta.norte)
	repositorio := postgres.NuevoRepositorio(ruta.pool)

	detalle, err := repositorio.Detalle(t.Context(), salida, 1, 5)
	if err != nil {
		t.Fatalf("Detalle() = %v", err)
	}
	if detalle.Sube.Terminal != "Terminal Lima Norte" {
		t.Errorf("Detalle().Sube.Terminal = %q, quiere la terminal que eligió la salida", detalle.Sube.Terminal)
	}
}

func TestDetalleQueNoExiste(t *testing.T) {
	ruta := rutaDelNorte(t)
	salida := ruta.salida(t, enLima(t, "2026-12-10 20:00"))
	cancelada := ruta.salidaEnBus(t, ruta.nuevoBus(t, "PRY-002"), enLima(t, "2026-12-10 22:00"))
	ejecutar(t, ruta.pool, "UPDATE salidas SET cancelada = true WHERE id = $1", cancelada)
	repositorio := postgres.NuevoRepositorio(ruta.pool)

	pruebas := []struct {
		nombre     string
		salida     int64
		sube, baja int
	}{
		{nombre: "una salida que no existe", salida: salida + 100, sube: 2, baja: 3},
		{nombre: "una salida cancelada", salida: cancelada, sube: 2, baja: 3},
		{nombre: "bajar antes de subir", salida: salida, sube: 3, baja: 2},
		{nombre: "una parada que la ruta no tiene", salida: salida, sube: 2, baja: 9},
		{nombre: "un tramo sin tarifa", salida: salida, sube: 1, baja: 2},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			_, err := repositorio.Detalle(t.Context(), p.salida, p.sube, p.baja)
			if !errors.Is(err, dominio.ErrViajeNoEncontrado) {
				t.Errorf("Detalle(%d, %d, %d) = %v, quiere %v", p.salida, p.sube, p.baja, err, dominio.ErrViajeNoEncontrado)
			}
		})
	}
}
