package aplicacion_test

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/andr2116d/puriy/backend/internal/reserva/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

type llavesFalsas struct{}

func (llavesFalsas) Cifrar(_ context.Context, datos []byte) ([]byte, error) {
	return append([]byte("cifrado:"), bytes.ToUpper(datos)...), nil
}

func (llavesFalsas) Huella(_ context.Context, datos []byte) ([]byte, error) {
	return append([]byte("huella:"), datos...), nil
}

type comprasEnMemoria struct {
	compra   dominio.Compra
	guardado aplicacion.ViajerosProtegidos
}

func (c *comprasEnMemoria) Compra(context.Context, string, string) (dominio.Compra, error) {
	return c.compra, nil
}

func (c *comprasEnMemoria) GuardarViajeros(_ context.Context, _ dominio.Compra, protegidos aplicacion.ViajerosProtegidos, _ time.Time) error {
	c.guardado = protegidos
	return nil
}

func TestGuardarViajeros(t *testing.T) {
	viajeros := dominio.Viajeros{
		Pasajeros: []dominio.Pasajero{{Asiento: 3, TipoDocumento: "pas", NumeroDocumento: " ab123456 ", Nombres: " Ana ", Apellidos: "Quispe", Nacimiento: time.Date(1990, 1, 1, 0, 0, 0, 0, time.UTC)}},
		Contacto:  dominio.Contacto{Correo: " Ana@Correo.test ", Celular: "987654321", TipoDocumento: "dni", NumeroDocumento: " 70000001 "},
	}
	compra := dominio.Compra{ID: "c-1", VenceEn: ahora.Add(time.Minute), Asientos: []dominio.Apartado{{Asiento: 3}}}

	t.Run("normaliza, cifra y calcula la huella del documento", func(t *testing.T) {
		compras := &comprasEnMemoria{compra: compra}

		err := aplicacion.NuevosDatos(compras, llavesFalsas{}, func() time.Time { return ahora }).Guardar(t.Context(), "c-1", "sub-1", viajeros)

		if err != nil || len(compras.guardado.Pasajeros) != 1 {
			t.Fatalf("Guardar() = %v con %d pasajeros, quiere nil con 1", err, len(compras.guardado.Pasajeros))
		}
		p := compras.guardado.Pasajeros[0]
		if string(p.Huella) != "huella:PAS AB123456" || !bytes.HasPrefix(p.Datos, []byte("cifrado:")) || !bytes.HasPrefix(compras.guardado.Contacto, []byte("cifrado:")) {
			t.Errorf("pasajero guardado = huella %q, datos %q", p.Huella, p.Datos)
		}
	})

	t.Run("calcula la huella del correo y del documento de quien compra", func(t *testing.T) {
		compras := &comprasEnMemoria{compra: compra}

		err := aplicacion.NuevosDatos(compras, llavesFalsas{}, func() time.Time { return ahora }).Guardar(t.Context(), "c-1", "sub-1", viajeros)

		guardado := compras.guardado
		if err != nil || string(guardado.HuellaCorreo) != "huella:ana@correo.test" || string(guardado.HuellaDocumento) != "huella:DNI 70000001" {
			t.Errorf("Guardar() = %v con huellas %q y %q, quiere el correo y el documento normalizados", err, guardado.HuellaCorreo, guardado.HuellaDocumento)
		}
	})

	t.Run("no guarda si los apartados vencieron", func(t *testing.T) {
		vencida := compra
		vencida.VenceEn = ahora
		compras := &comprasEnMemoria{compra: vencida}

		err := aplicacion.NuevosDatos(compras, llavesFalsas{}, func() time.Time { return ahora }).Guardar(t.Context(), "c-1", "sub-1", viajeros)

		if !errors.Is(err, dominio.ErrCompraVencida) || compras.guardado.Pasajeros != nil {
			t.Errorf("Guardar() = %v, quiere %v sin guardar nada", err, dominio.ErrCompraVencida)
		}
	})
}
