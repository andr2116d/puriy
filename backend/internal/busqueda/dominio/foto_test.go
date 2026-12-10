package dominio_test

import (
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/andr2116d/puriy/backend/internal/busqueda/dominio"
	fotodominio "github.com/andr2116d/puriy/backend/internal/foto/dominio"
)

func TestFotoPublicada(t *testing.T) {
	t.Run("da las versiones de 400 y 800 px y nunca la original", func(t *testing.T) {
		foto, err := dominio.FotoPublicada("originales/buses/7/abc.png")
		if err != nil {
			t.Fatalf("FotoPublicada() = %v, quiere nil", err)
		}

		quiere := dominio.FotoDelBus{Versiones: []dominio.VersionDeFoto{
			{Ancho: 400, Clave: "fotos/400/buses/7/abc.jpg"},
			{Ancho: 800, Clave: "fotos/800/buses/7/abc.jpg"},
		}}
		if diff := cmp.Diff(quiere, foto); diff != "" {
			t.Errorf("foto (-quiere +tiene):\n%s", diff)
		}
	})

	t.Run("rechaza una clave que no es de una original", func(t *testing.T) {
		if _, err := dominio.FotoPublicada("fotos/800/buses/7/abc.jpg"); !errors.Is(err, fotodominio.ErrNoEsOriginal) {
			t.Errorf("FotoPublicada() = %v, quiere %v", err, fotodominio.ErrNoEsOriginal)
		}
	})
}

func TestFotoDesdeUnOrigen(t *testing.T) {
	foto, _ := dominio.FotoPublicada("originales/buses/7/abc.jpg")

	for _, origen := range []string{"https://d123.cloudfront.net", "https://d123.cloudfront.net/"} {
		t.Run(origen, func(t *testing.T) {
			conEnlaces := foto.Desde(origen)

			quiere := []string{"https://d123.cloudfront.net/fotos/400/buses/7/abc.jpg", "https://d123.cloudfront.net/fotos/800/buses/7/abc.jpg"}
			var enlaces []string
			for _, version := range conEnlaces.Versiones {
				enlaces = append(enlaces, version.URL)
			}
			if diff := cmp.Diff(quiere, enlaces); diff != "" {
				t.Errorf("enlaces (-quiere +tiene):\n%s", diff)
			}
			if foto.Versiones[0].URL != "" {
				t.Error("Desde() cambió la foto original en vez de devolver una copia")
			}
		})
	}
}
