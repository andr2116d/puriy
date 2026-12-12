package main

import (
	"fmt"

	"github.com/andr2116d/puriy/backend/internal/basedatos"
)

type configuracion struct {
	base       basedatos.Configuracion
	bucket     string
	llaveDatos string
}

// leerConfiguracion lee la base de BASE_DATOS_*, que en AWS apunta al RDS Proxy, el bucket donde se
// guarda el manifiesto y la llave que descifra los datos de los pasajeros.
func leerConfiguracion(variable func(string) string) (configuracion, error) {
	config := configuracion{
		bucket:     variable("BUCKET_DOCUMENTOS"),
		llaveDatos: variable("LLAVE_DATOS_PERSONALES"),
	}
	for nombre, valor := range map[string]string{
		"BUCKET_DOCUMENTOS": config.bucket, "LLAVE_DATOS_PERSONALES": config.llaveDatos,
	} {
		if valor == "" {
			return configuracion{}, fmt.Errorf("falta la variable de entorno %s", nombre)
		}
	}
	base, err := basedatos.LeerConfiguracion(variable)
	if err != nil {
		return configuracion{}, err
	}
	config.base = base
	return config, nil
}
