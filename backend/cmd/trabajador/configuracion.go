package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/andr2116d/puriy/backend/internal/basedatos"
)

type configuracion struct {
	base  basedatos.Configuracion
	temas map[string]string
}

// leerConfiguracion lee la base de BASE_DATOS_* y el ARN del tema de cada clase de evento de
// TEMAS_EVENTOS, un JSON como {"ventas": "arn:aws:sns:...:puriy-project-dev-ventas.fifo"}.
func leerConfiguracion(variable func(string) string) (configuracion, error) {
	texto := variable("TEMAS_EVENTOS")
	if texto == "" {
		return configuracion{}, errors.New("falta la variable de entorno TEMAS_EVENTOS")
	}
	var temas map[string]string
	if err := json.Unmarshal([]byte(texto), &temas); err != nil {
		return configuracion{}, fmt.Errorf("TEMAS_EVENTOS debe ser un JSON con el ARN de cada tema: %w", err)
	}
	for clase, arn := range temas {
		if !strings.HasPrefix(arn, "arn:aws:sns:") || !strings.HasSuffix(arn, ".fifo") {
			return configuracion{}, fmt.Errorf("el tema de %s debe ser el ARN de un tema SNS FIFO, no %q", clase, arn)
		}
	}
	base, err := basedatos.LeerConfiguracion(variable)
	if err != nil {
		return configuracion{}, err
	}
	return configuracion{base: base, temas: temas}, nil
}
