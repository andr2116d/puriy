package main

import (
	"errors"

	"github.com/andr2116d/puriy/backend/internal/basedatos"
)

type configuracion struct {
	base       basedatos.Configuracion
	llaveDatos string
}

// leerConfiguracion lee la base de BASE_DATOS_*, que en AWS apunta al RDS Proxy, y la llave con la
// que la API cifró los datos del registro.
func leerConfiguracion(variable func(string) string) (configuracion, error) {
	llave := variable("LLAVE_DATOS_PERSONALES")
	if llave == "" {
		return configuracion{}, errors.New("falta la variable de entorno LLAVE_DATOS_PERSONALES")
	}
	base, err := basedatos.LeerConfiguracion(variable)
	if err != nil {
		return configuracion{}, err
	}
	return configuracion{base: base, llaveDatos: llave}, nil
}
