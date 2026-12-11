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

func TestPagoResolverCon(t *testing.T) {
	pruebas := []struct {
		nombre string
		cargo  dominio.Cargo
		existe bool
		quiere dominio.Resolucion
	}{
		{nombre: "la pasarela aprobó el cobro", cargo: dominio.Cargo{ID: "chr_1", Estado: dominio.CargoAprobado}, existe: true, quiere: dominio.Vender},
		{nombre: "la pasarela rechazó el cobro", cargo: dominio.Cargo{ID: "chr_1", Estado: dominio.CargoRechazado}, existe: true, quiere: dominio.Cancelar},
		{nombre: "la pasarela no tiene ningún cobro", existe: false, quiere: dominio.Cancelar},
		{nombre: "la pasarela todavía no decide", cargo: dominio.Cargo{ID: "chr_1"}, existe: true, quiere: dominio.Esperar},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			if obtenido := dominio.ResolverCon(p.cargo, p.existe); obtenido != p.quiere {
				t.Errorf("ResolverCon(%+v, %v) = %v, quiere %v", p.cargo, p.existe, obtenido, p.quiere)
			}
		})
	}
}

func TestPagoSinResolver(t *testing.T) {
	pruebas := []struct {
		estado dominio.EstadoDePago
		quiere bool
	}{
		{estado: dominio.EnCurso, quiere: true},
		{estado: dominio.EnRevision, quiere: true},
		{estado: dominio.Aprobado},
		{estado: dominio.Rechazado},
		{estado: dominio.Devuelto},
	}
	for _, p := range pruebas {
		t.Run(string(p.estado), func(t *testing.T) {
			if obtenido := (dominio.Pago{Estado: p.estado}).SinResolver(); obtenido != p.quiere {
				t.Errorf("Pago{%s}.SinResolver() = %v, quiere %v", p.estado, obtenido, p.quiere)
			}
		})
	}
}
