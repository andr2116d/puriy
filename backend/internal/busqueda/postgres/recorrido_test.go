package postgres_test

import (
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/andr2116d/puriy/backend/internal/busqueda/dominio"
	"github.com/andr2116d/puriy/backend/internal/busqueda/postgres"
)

func TestRecorrido(t *testing.T) {
	ruta := rutaDelNorte(t)
	salida := ruta.salida(t, enLima(t, "2026-12-10 20:00"))
	ejecutar(t, ruta.pool, "INSERT INTO terminales_de_salida (salida_id, orden, terminal_id) VALUES ($1, 1, $2)", salida, ruta.norte)
	repositorio := postgres.NuevoRepositorio(ruta.pool)

	paradas, err := repositorio.Recorrido(t.Context(), salida)
	if err != nil {
		t.Fatalf("Recorrido() = %v", err)
	}

	quiere := []dominio.Parada{
		{Orden: 1, Ciudad: "Lima", Terminal: "Terminal Lima Norte", Hora: enLima(t, "2026-12-10 20:00")},
		{Orden: 2, Ciudad: "Trujillo", Terminal: "Terminal Trujillo", Hora: enLima(t, "2026-12-11 05:00")},
		{Orden: 3, Ciudad: "Chiclayo", Terminal: "Terminal Chiclayo", Hora: enLima(t, "2026-12-11 09:00")},
		{Orden: 4, Ciudad: "Piura", Terminal: "Terminal Piura", Hora: enLima(t, "2026-12-11 12:30")},
		{Orden: 5, Ciudad: "Tumbes", Terminal: "Terminal Tumbes", Hora: enLima(t, "2026-12-11 17:30")},
	}
	if diff := cmp.Diff(quiere, paradas); diff != "" {
		t.Errorf("Recorrido() (-quiere +tiene):\n%s", diff)
	}
}

func TestRecorridoQueNoExiste(t *testing.T) {
	ruta := rutaDelNorte(t)
	cancelada := ruta.salida(t, enLima(t, "2026-12-10 20:00"))
	ejecutar(t, ruta.pool, "UPDATE salidas SET cancelada = true WHERE id = $1", cancelada)
	repositorio := postgres.NuevoRepositorio(ruta.pool)

	for nombre, salida := range map[string]int64{"cancelada": cancelada, "que no existe": cancelada + 100} {
		t.Run(nombre, func(t *testing.T) {
			if _, err := repositorio.Recorrido(t.Context(), salida); !errors.Is(err, dominio.ErrViajeNoEncontrado) {
				t.Errorf("Recorrido(%d) = %v, quiere %v", salida, err, dominio.ErrViajeNoEncontrado)
			}
		})
	}
}
