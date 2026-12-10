package dominio

import fotodominio "github.com/andr2116d/puriy/backend/internal/foto/dominio"

// VersionDeFoto es una foto reducida a un ancho, publicada en el bucket de medios.
type VersionDeFoto struct {
	Ancho int
	Clave string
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
