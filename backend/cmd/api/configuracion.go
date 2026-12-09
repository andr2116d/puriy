package main

import (
	"fmt"
	"strings"

	"github.com/andr2116d/puriy/backend/internal/acceso/cognito"
	"github.com/andr2116d/puriy/backend/internal/basedatos"
)

const puertoPorDefecto = "8080"

type configuracion struct {
	puerto   string
	emisores []cognito.Emisor
	base     basedatos.Configuracion
	// bucketMedios es donde se suben las fotos de los buses con un enlace firmado.
	bucketMedios string
}

func leerConfiguracion(variable func(string) string) (configuracion, error) {
	c := configuracion{puerto: variable("PUERTO")}
	if c.puerto == "" {
		c.puerto = puertoPorDefecto
	}

	grupos := []struct {
		sufijo   string
		personal bool
	}{
		{sufijo: "PASAJEROS"},
		{sufijo: "PERSONAL", personal: true},
	}
	for _, g := range grupos {
		emisor, err := requerida(variable, "COGNITO_EMISOR_"+g.sufijo)
		if err != nil {
			return configuracion{}, err
		}
		cliente, err := requerida(variable, "COGNITO_CLIENTE_"+g.sufijo)
		if err != nil {
			return configuracion{}, err
		}
		emisor = strings.TrimSuffix(emisor, "/")
		c.emisores = append(c.emisores, cognito.Emisor{
			URL:       emisor,
			URLLlaves: emisor + "/.well-known/jwks.json",
			ClienteID: cliente,
			Personal:  g.personal,
		})
	}
	base, err := basedatos.LeerConfiguracion(variable)
	if err != nil {
		return configuracion{}, err
	}
	c.base = base
	c.bucketMedios, err = requerida(variable, "BUCKET_MEDIOS")
	if err != nil {
		return configuracion{}, err
	}
	return c, nil
}

func requerida(variable func(string) string, nombre string) (string, error) {
	valor := variable(nombre)
	if valor == "" {
		return "", fmt.Errorf("falta la variable de entorno %s", nombre)
	}
	return valor, nil
}
