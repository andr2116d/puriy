package dominio_test

import (
	"regexp"
	"testing"

	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

func TestNuevoCodigo(t *testing.T) {
	formato := regexp.MustCompile(`^[A-HJ-NP-Z2-9]{6}$`)
	vistos := map[string]bool{}
	for range 200 {
		codigo := dominio.NuevoCodigo()
		if !formato.MatchString(codigo) {
			t.Fatalf("NuevoCodigo() = %q, quiere 6 caracteres sin los que se confunden", codigo)
		}
		vistos[codigo] = true
	}
	if len(vistos) < 199 {
		t.Errorf("de 200 códigos solo %d son distintos", len(vistos))
	}
}

func TestPareceTarjeta(t *testing.T) {
	pruebas := []struct {
		texto  string
		quiere bool
	}{
		{texto: `{"token":"tkn_prueba_aprobada"}`},
		{texto: `{"token":"4111111111111111"}`, quiere: true},
		{texto: `{"tarjeta":"4111 1111 1111 1111"}`, quiere: true},
		{texto: `{"numero":"3782-822463-10005"}`, quiere: true},
		{texto: `{"celular":"987654321"}`},
	}
	for _, p := range pruebas {
		if obtenido := dominio.PareceTarjeta(p.texto); obtenido != p.quiere {
			t.Errorf("PareceTarjeta(%s) = %v, quiere %v", p.texto, obtenido, p.quiere)
		}
	}
}
