package main

import (
	"errors"

	"github.com/andr2116d/puriy/backend/internal/basedatos"
)

type configuracion struct {
	base        basedatos.Configuracion
	llaveHuella string
}

// leerConfiguracion lee la base de BASE_DATOS_*, que en AWS apunta al RDS Proxy, y la llave con la
// que la API guardó las huellas del contacto.
func leerConfiguracion(variable func(string) string) (configuracion, error) {
	config := configuracion{llaveHuella: variable("LLAVE_HUELLA")}
	if config.llaveHuella == "" {
		return configuracion{}, errors.New("falta la variable de entorno LLAVE_HUELLA")
	}
	base, err := basedatos.LeerConfiguracion(variable)
	if err != nil {
		return configuracion{}, err
	}
	config.base = base
	return config, nil
}
