package main

import (
	"fmt"

	"github.com/andr2116d/puriy/backend/internal/basedatos"
)

type configuracion struct {
	base       basedatos.Configuracion
	bucket     string
	llaveDatos string
	llaveFirma string
}

// leerConfiguracion lee la base de BASE_DATOS_*, que en AWS apunta al RDS Proxy.
func leerConfiguracion(variable func(string) string) (configuracion, error) {
	config := configuracion{
		bucket:     variable("BUCKET_DOCUMENTOS"),
		llaveDatos: variable("LLAVE_DATOS_PERSONALES"),
		llaveFirma: variable("LLAVE_FIRMA_BOLETOS"),
	}
	for nombre, valor := range map[string]string{
		"BUCKET_DOCUMENTOS": config.bucket, "LLAVE_DATOS_PERSONALES": config.llaveDatos, "LLAVE_FIRMA_BOLETOS": config.llaveFirma,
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
