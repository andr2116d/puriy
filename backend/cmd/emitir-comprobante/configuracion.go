package main

import (
	"fmt"
	"strconv"

	"github.com/andr2116d/puriy/backend/internal/basedatos"
)

type configuracion struct {
	base           basedatos.Configuracion
	bucket         string
	colaURL        string
	llaveDatos     string
	secreto        string
	proveedorCaido bool
}

// leerConfiguracion lee la base de BASE_DATOS_*, que en AWS apunta al RDS Proxy. PROVEEDOR_CAIDO
// en true hace que el proveedor simulado responda 503, para ver los reintentos y la alarma.
func leerConfiguracion(variable func(string) string) (configuracion, error) {
	config := configuracion{
		bucket:     variable("BUCKET_DOCUMENTOS"),
		colaURL:    variable("COLA_COMPROBANTES_URL"),
		llaveDatos: variable("LLAVE_DATOS_PERSONALES"),
		secreto:    variable("PROVEEDOR_SECRETO"),
	}
	for nombre, valor := range map[string]string{
		"BUCKET_DOCUMENTOS": config.bucket, "COLA_COMPROBANTES_URL": config.colaURL,
		"LLAVE_DATOS_PERSONALES": config.llaveDatos, "PROVEEDOR_SECRETO": config.secreto,
	} {
		if valor == "" {
			return configuracion{}, fmt.Errorf("falta la variable de entorno %s", nombre)
		}
	}
	if texto := variable("PROVEEDOR_CAIDO"); texto != "" {
		caido, err := strconv.ParseBool(texto)
		if err != nil {
			return configuracion{}, fmt.Errorf("PROVEEDOR_CAIDO debe ser true o false: %w", err)
		}
		config.proveedorCaido = caido
	}
	base, err := basedatos.LeerConfiguracion(variable)
	if err != nil {
		return configuracion{}, err
	}
	config.base = base
	return config, nil
}
