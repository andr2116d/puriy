package dominio

import (
	"slices"
	"strings"

	fotodominio "github.com/andr2116d/puriy/backend/internal/foto/dominio"
)

// VersionDeFoto es una foto reducida a un ancho, publicada en el bucket de medios.
type VersionDeFoto struct {
	Ancho int
	Clave string
	URL   string
}

// FotoDelBus son las versiones publicadas de una foto, para que cada pantalla pida la que le
// queda. La original no se publica.
type FotoDelBus struct {
	Versiones []VersionDeFoto
}

// FotoPublicada da las versiones de la foto que se subió con esa clave original.
func FotoPublicada(original string) (FotoDelBus, error) {
	var foto FotoDelBus
	for _, ancho := range fotodominio.Anchos() {
		clave, err := fotodominio.ClaveDeTamanio(original, ancho)
		if err != nil {
			return FotoDelBus{}, err
		}
		foto.Versiones = append(foto.Versiones, VersionDeFoto{Ancho: ancho, Clave: clave})
	}
	return foto, nil
}

// Desde da la foto con el enlace de cada versión en el origen que sirve las fotos, como la
// distribución de CloudFront. Las fotos nunca pasan por la API.
func (f FotoDelBus) Desde(origen string) FotoDelBus {
	versiones := slices.Clone(f.Versiones)
	for i := range versiones {
		versiones[i].URL = strings.TrimSuffix(origen, "/") + "/" + versiones[i].Clave
	}
	return FotoDelBus{Versiones: versiones}
}
