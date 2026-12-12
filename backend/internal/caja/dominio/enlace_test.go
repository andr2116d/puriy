package dominio_test

import (
	"testing"
	"time"

	"github.com/andr2116d/puriy/backend/internal/caja/dominio"
)

func TestEstadoDelEnlace(t *testing.T) {
	vence := ahora.Add(dominio.VigenciaDelEnlace)
	pruebas := []struct {
		nombre string
		enlace dominio.Enlace
		en     time.Time
		quiere dominio.EstadoDeEnlace
	}{
		{nombre: "recién mandado", enlace: dominio.Enlace{VenceEn: vence, Secreto: "s"}, en: ahora, quiere: dominio.Pendiente},
		{nombre: "un segundo antes de vencer", enlace: dominio.Enlace{VenceEn: vence, Secreto: "s"}, en: vence.Add(-time.Second), quiere: dominio.Pendiente},
		{nombre: "justo al vencer", enlace: dominio.Enlace{VenceEn: vence, Secreto: "s"}, en: vence, quiere: dominio.Vencido},
		{nombre: "la compra ya se borró", enlace: dominio.Enlace{VenceEn: vence}, en: ahora, quiere: dominio.Vencido},
		{nombre: "el banco no responde", enlace: dominio.Enlace{VenceEn: vence, CobroSinResolver: true}, en: vence.Add(time.Hour), quiere: dominio.EnRevision},
		{nombre: "pagado", enlace: dominio.Enlace{VenceEn: vence, Codigo: "K7Q2MP"}, en: vence.Add(time.Hour), quiere: dominio.Pagado},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			if estado := p.enlace.Estado(p.en); estado != p.quiere {
				t.Errorf("Estado() = %q, quiere %q", estado, p.quiere)
			}
		})
	}
}

func TestDireccion(t *testing.T) {
	if d := dominio.Direccion("https://puriy.pe", "c-1", "secreto"); d != "https://puriy.pe/pagar/c-1#secreto" {
		t.Errorf("Direccion() = %q, quiere el secreto después del #", d)
	}
}
