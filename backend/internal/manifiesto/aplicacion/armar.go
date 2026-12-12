// Package aplicacion arma el manifiesto de una salida con quienes ya subieron al bus.
package aplicacion

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	manifiesto "github.com/andr2116d/puriy/backend/internal/manifiesto/dominio"
	reserva "github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

// Salida es lo que el manifiesto necesita saber de la salida: su ruta y cuándo parte.
type Salida struct {
	Ruta   string
	SaleEn time.Time
}

// ErrSalidaNoExiste avisa que la salida pedida no está en la base.
var ErrSalidaNoExiste = errors.New("la salida no existe")

type Repositorio interface {
	Salida(ctx context.Context, salidaID int64) (Salida, error)
	Embarcados(ctx context.Context, salidaID int64) ([]reserva.Embarcado, error)
}

type Descifrador interface {
	Descifrar(ctx context.Context, datos []byte) ([]byte, error)
}

type Armador struct {
	repositorio Repositorio
	descifrador Descifrador
}

func NuevoArmador(repositorio Repositorio, descifrador Descifrador) *Armador {
	return &Armador{repositorio: repositorio, descifrador: descifrador}
}

// Armar lista a quienes subieron a la salida con su nombre, su documento y su tramo. Si no puede
// descifrar a alguien falla y no devuelve un manifiesto incompleto: quien lo pidió lo reintenta.
func (a *Armador) Armar(ctx context.Context, salidaID int64) (manifiesto.Manifiesto, error) {
	salida, err := a.repositorio.Salida(ctx, salidaID)
	if err != nil {
		return manifiesto.Manifiesto{}, fmt.Errorf("leer la salida %d: %w", salidaID, err)
	}
	embarcados, err := a.repositorio.Embarcados(ctx, salidaID)
	if err != nil {
		return manifiesto.Manifiesto{}, fmt.Errorf("leer los embarcados de la salida %d: %w", salidaID, err)
	}
	filas := make([]manifiesto.Fila, 0, len(embarcados))
	for _, e := range embarcados {
		pasajero, err := a.pasajero(ctx, e.Datos)
		if err != nil {
			return manifiesto.Manifiesto{}, fmt.Errorf("leer al pasajero del asiento %d: %w", e.Asiento, err)
		}
		filas = append(filas, manifiesto.Fila{
			Asiento:   e.Asiento,
			Nombre:    pasajero.Apellidos + ", " + pasajero.Nombres,
			Documento: pasajero.TipoDocumento + " " + pasajero.NumeroDocumento,
			Tramo:     e.Origen + " - " + e.Destino,
		})
	}
	return manifiesto.Nuevo(salidaID, salida.Ruta, salida.SaleEn, filas), nil
}

func (a *Armador) pasajero(ctx context.Context, cifrado []byte) (reserva.Pasajero, error) {
	datos, err := a.descifrador.Descifrar(ctx, cifrado)
	if err != nil {
		return reserva.Pasajero{}, fmt.Errorf("descifrar: %w", err)
	}
	var pasajero reserva.Pasajero
	if err := json.Unmarshal(datos, &pasajero); err != nil {
		return reserva.Pasajero{}, fmt.Errorf("leer los datos: %w", err)
	}
	return pasajero, nil
}
