package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

// Hasta cinco pasajeros con sus nombres más largos caben de sobra.
const maximoCuerpoViajeros = 16 * 1024

type Datos interface {
	Guardar(ctx context.Context, compraID, titular string, viajeros dominio.Viajeros) error
}

type pasajero struct {
	Asiento         int    `json:"asiento"`
	TipoDocumento   string `json:"tipoDocumento"`
	NumeroDocumento string `json:"numeroDocumento"`
	Nombres         string `json:"nombres"`
	Apellidos       string `json:"apellidos"`
	FechaNacimiento string `json:"fechaNacimiento"`
}

type viajeros struct {
	Pasajeros []pasajero `json:"pasajeros"`
	Contacto  struct {
		Correo          string `json:"correo"`
		Celular         string `json:"celular"`
		TipoDocumento   string `json:"tipoDocumento"`
		NumeroDocumento string `json:"numeroDocumento"`
	} `json:"contacto"`
	RUC string `json:"ruc"`
}

// guardarViajeros nunca escribe en los logs lo que llega en el pedido: son datos personales.
func (m manejador) guardarViajeros(w http.ResponseWriter, r *http.Request) {
	var cuerpo viajeros
	titular, ok := titularDe(r)
	errCuerpo := json.NewDecoder(http.MaxBytesReader(w, r.Body, maximoCuerpoViajeros)).Decode(&cuerpo)
	if !ok || errCuerpo != nil {
		pedidoInvalido(w, r)
		return
	}
	datos, err := aViajeros(cuerpo)
	if err == nil {
		err = m.datos.Guardar(r.Context(), r.PathValue("compra"), titular, datos)
	}
	if err != nil {
		responderError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func aViajeros(cuerpo viajeros) (dominio.Viajeros, error) {
	datos := dominio.Viajeros{
		Contacto: dominio.Contacto{
			Correo:          cuerpo.Contacto.Correo,
			Celular:         cuerpo.Contacto.Celular,
			TipoDocumento:   cuerpo.Contacto.TipoDocumento,
			NumeroDocumento: cuerpo.Contacto.NumeroDocumento,
		},
		RUC: cuerpo.RUC,
	}
	for i, p := range cuerpo.Pasajeros {
		nacimiento, err := time.Parse(time.DateOnly, p.FechaNacimiento)
		if err != nil {
			return dominio.Viajeros{}, dominio.DatoInvalido{Campo: fmt.Sprintf("pasajeros.%d.fechaNacimiento", i), Regla: dominio.ErrNacimientoInvalido}
		}
		datos.Pasajeros = append(datos.Pasajeros, dominio.Pasajero{
			Asiento:         p.Asiento,
			TipoDocumento:   p.TipoDocumento,
			NumeroDocumento: p.NumeroDocumento,
			Nombres:         p.Nombres,
			Apellidos:       p.Apellidos,
			Nacimiento:      nacimiento,
		})
	}
	return datos, nil
}

// mensajeDeDato es lo que se le dice al pasajero junto al campo que no cumple.
func mensajeDeDato(regla error) string {
	mensajes := map[error]string{
		dominio.ErrFaltanPasajeros:    "Completa los datos de un pasajero por cada asiento.",
		dominio.ErrDocumentoInvalido:  "Revisa el número de documento.",
		dominio.ErrNombreInvalido:     "Escribe hasta 50 caracteres.",
		dominio.ErrNacimientoInvalido: "Revisa la fecha de nacimiento.",
		dominio.ErrCorreoInvalido:     "Revisa el correo.",
		dominio.ErrCelularInvalido:    "El celular tiene 9 dígitos y empieza con 9.",
		dominio.ErrRUCInvalido:        "El RUC tiene 11 dígitos.",
	}
	for conocida, mensaje := range mensajes {
		if errors.Is(regla, conocida) {
			return mensaje
		}
	}
	return "El pedido no es válido."
}

func responderDatoInvalido(w http.ResponseWriter, r *http.Request, invalido dominio.DatoInvalido) {
	responder(w, r, http.StatusBadRequest, map[string]string{"error": mensajeDeDato(invalido.Regla), "codigo": "datos-invalidos", "campo": invalido.Campo})
}
