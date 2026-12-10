package postgres_test

import (
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/andr2116d/puriy/backend/internal/busqueda/dominio"
	"github.com/andr2116d/puriy/backend/internal/busqueda/postgres"
)

func TestTerminalDeEmbarque(t *testing.T) {
	ruta := rutaDelNorte(t)
	ejecutar(t, ruta.pool, "UPDATE terminales SET direccion = 'Av. España 2650', referencia = 'Cerca del óvalo Larco' WHERE nombre = 'Terminal Trujillo'")
	ejecutar(t, ruta.pool, "UPDATE terminales SET direccion = 'Av. Túpac Amaru 1300' WHERE nombre = 'Terminal Lima Norte'")
	salida := ruta.salida(t, enLima(t, "2026-12-10 20:00"))
	ejecutar(t, ruta.pool, "INSERT INTO terminales_de_salida (salida_id, orden, terminal_id) VALUES ($1, 1, $2)", salida, ruta.norte)
	repositorio := postgres.NuevoRepositorio(ruta.pool)

	pruebas := []struct {
		nombre string
		sube   int
		quiere dominio.TerminalDeEmbarque
	}{
		{
			nombre: "la terminal de la ruta con su dirección y referencia",
			sube:   2,
			quiere: dominio.TerminalDeEmbarque{Nombre: "Terminal Trujillo", Ciudad: "Trujillo", Direccion: "Av. España 2650", Referencia: "Cerca del óvalo Larco"},
		},
		{
			nombre: "la terminal que eligió la salida en vez de la de la ruta",
			sube:   1,
			quiere: dominio.TerminalDeEmbarque{Nombre: "Terminal Lima Norte", Ciudad: "Lima", Direccion: "Av. Túpac Amaru 1300"},
		},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			terminal, err := repositorio.TerminalDeEmbarque(t.Context(), salida, p.sube)
			if err != nil {
				t.Fatalf("TerminalDeEmbarque() = %v", err)
			}
			if diff := cmp.Diff(p.quiere, terminal); diff != "" {
				t.Errorf("TerminalDeEmbarque() (-quiere +tiene):\n%s", diff)
			}
		})
	}

	t.Run("una parada que la ruta no tiene", func(t *testing.T) {
		if _, err := repositorio.TerminalDeEmbarque(t.Context(), salida, 9); !errors.Is(err, dominio.ErrViajeNoEncontrado) {
			t.Errorf("TerminalDeEmbarque(parada 9) = %v, quiere %v", err, dominio.ErrViajeNoEncontrado)
		}
	})
}
