// Package dominio define los eventos que el núcleo guarda junto con cada cambio importante, en la
// misma transacción, para publicarlos después.
package dominio

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
)

const (
	// SNS FIFO acepta un grupo de mensajes de hasta 128 caracteres.
	maximoGrupo = 128
	// SNS acepta mensajes de hasta 256 KB; el resto queda para los atributos y el sobre del mensaje.
	maximoDatos = 200 * 1024
)

// ErrEventoInvalido indica un evento que SNS rechazaría o que ningún consumidor sabría leer.
var ErrEventoInvalido = errors.New("evento inválido")

var (
	formatoTema = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)
	formatoTipo = regexp.MustCompile(`^[A-Z][A-Za-z0-9]*$`)
)

// Evento es un hecho del negocio que otros servicios necesitan saber, como una venta confirmada.
// Tema es la clase de evento y decide a qué tema de SNS va; Grupo es lo que debe llegar en orden,
// como una compra.
type Evento struct {
	tema  string
	tipo  string
	grupo string
	datos []byte
}

// Nuevo arma un evento y falla con ErrEventoInvalido si algo no cumple lo que piden SNS FIFO y los
// consumidores.
func Nuevo(tema, tipo, grupo string, datos []byte) (Evento, error) {
	switch {
	case !formatoTema.MatchString(tema):
		return Evento{}, fmt.Errorf("%w: el tema %q debe ir en minúsculas, como ventas", ErrEventoInvalido, tema)
	case !formatoTipo.MatchString(tipo):
		return Evento{}, fmt.Errorf("%w: el tipo %q debe ir en PascalCase, como VentaConfirmada", ErrEventoInvalido, tipo)
	case grupo == "" || len(grupo) > maximoGrupo:
		return Evento{}, fmt.Errorf("%w: el grupo debe tener entre 1 y %d caracteres", ErrEventoInvalido, maximoGrupo)
	case len(datos) > maximoDatos:
		return Evento{}, fmt.Errorf("%w: los datos pasan de %d bytes", ErrEventoInvalido, maximoDatos)
	case !json.Valid(datos):
		return Evento{}, fmt.Errorf("%w: los datos deben ser JSON", ErrEventoInvalido)
	}
	return Evento{tema: tema, tipo: tipo, grupo: grupo, datos: append([]byte(nil), datos...)}, nil
}

// Tema es la clase de evento, como ventas o salidas.
func (e Evento) Tema() string { return e.tema }

// Tipo es lo que pasó, como VentaConfirmada.
func (e Evento) Tipo() string { return e.tipo }

// Grupo es lo que debe llegar en orden, como una compra.
func (e Evento) Grupo() string { return e.grupo }

// Datos devuelve una copia del JSON del evento.
func (e Evento) Datos() []byte { return append([]byte(nil), e.datos...) }

// Guardado es un evento que ya está en la base, con el ID que lo deduplica al publicarlo.
type Guardado struct {
	ID     string
	Evento Evento
}
