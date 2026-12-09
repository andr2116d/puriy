package dominio_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/andr2116d/puriy/backend/internal/eventos/dominio"
)

func TestNuevo(t *testing.T) {
	datos := []byte(`{"ventaID":"v-1"}`)

	t.Run("arma el evento con su tema, tipo, grupo y datos", func(t *testing.T) {
		evento, err := dominio.Nuevo("ventas", "VentaConfirmada", "compra-1", datos)
		if err != nil {
			t.Fatalf("Nuevo() = %v, quiere nil", err)
		}
		if evento.Tema() != "ventas" || evento.Tipo() != "VentaConfirmada" || evento.Grupo() != "compra-1" || string(evento.Datos()) != string(datos) {
			t.Errorf("Nuevo() = %+v, quiere ventas, VentaConfirmada, compra-1 y sus datos", evento)
		}
	})

	t.Run("copia los datos para que nadie los cambie después", func(t *testing.T) {
		original := []byte(`{"a":1}`)
		evento, err := dominio.Nuevo("ventas", "VentaConfirmada", "compra-1", original)
		if err != nil {
			t.Fatalf("Nuevo() = %v, quiere nil", err)
		}
		original[2] = 'b'
		if string(evento.Datos()) != `{"a":1}` {
			t.Errorf("Datos() = %s después de cambiar el original, quiere {\"a\":1}", evento.Datos())
		}
	})

	pruebas := []struct {
		nombre string
		tema   string
		tipo   string
		grupo  string
		datos  []byte
	}{
		{nombre: "sin tema", tipo: "VentaConfirmada", grupo: "compra-1", datos: datos},
		{nombre: "tema con mayúsculas", tema: "Ventas", tipo: "VentaConfirmada", grupo: "compra-1", datos: datos},
		{nombre: "sin tipo", tema: "ventas", grupo: "compra-1", datos: datos},
		{nombre: "tipo que no es PascalCase", tema: "ventas", tipo: "venta_confirmada", grupo: "compra-1", datos: datos},
		{nombre: "sin grupo", tema: "ventas", tipo: "VentaConfirmada", datos: datos},
		{nombre: "grupo de más de 128 caracteres", tema: "ventas", tipo: "VentaConfirmada", grupo: strings.Repeat("a", 129), datos: datos},
		{nombre: "datos que no son JSON", tema: "ventas", tipo: "VentaConfirmada", grupo: "compra-1", datos: []byte("{")},
		{nombre: "sin datos", tema: "ventas", tipo: "VentaConfirmada", grupo: "compra-1"},
		{nombre: "datos de más de 200 KB", tema: "ventas", tipo: "VentaConfirmada", grupo: "compra-1", datos: []byte(`"` + strings.Repeat("a", 200*1024) + `"`)},
	}
	for _, p := range pruebas {
		t.Run("rechaza un evento "+p.nombre, func(t *testing.T) {
			_, err := dominio.Nuevo(p.tema, p.tipo, p.grupo, p.datos)
			if !errors.Is(err, dominio.ErrEventoInvalido) {
				t.Errorf("Nuevo(%q, %q, %q) = %v, quiere ErrEventoInvalido", p.tema, p.tipo, p.grupo, err)
			}
		})
	}

	t.Run("acepta un grupo de 128 caracteres justos", func(t *testing.T) {
		if _, err := dominio.Nuevo("ventas", "VentaConfirmada", strings.Repeat("a", 128), datos); err != nil {
			t.Errorf("Nuevo() con grupo de 128 = %v, quiere nil", err)
		}
	})
}
