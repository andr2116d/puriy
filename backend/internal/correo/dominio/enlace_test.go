package dominio_test

import (
	"strings"
	"testing"

	"github.com/andr2116d/puriy/backend/internal/correo/dominio"
)

func TestDelEnlace(t *testing.T) {
	correo := dominio.DelEnlace("ana@correo.pe", dominio.Enlace{
		Origen: "Trujillo", Destino: "Lima", MontoCentimos: 90_05, VenceEn: sale, Direccion: "https://puriy.pe/pagar/c-1#secreto",
	})

	if correo.Para != "ana@correo.pe" || correo.Asunto != "Paga tu viaje de Trujillo a Lima" || len(correo.Adjuntos) != 0 {
		t.Errorf("DelEnlace() = %+v", correo)
	}
	for _, parte := range []string{"S/ 90.05", "antes de las 20:00", "https://puriy.pe/pagar/c-1#secreto"} {
		if !strings.Contains(correo.Texto, parte) {
			t.Errorf("Texto no dice %q:\n%s", parte, correo.Texto)
		}
	}
}
