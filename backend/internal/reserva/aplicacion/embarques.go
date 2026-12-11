package aplicacion

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

// Embarcador marca como embarcado el boleto de una venta y su asiento en una salida. Falla con el
// motivo del rechazo: el boleto no existe, es de otra salida, está anulado o ya se usó.
type Embarcador interface {
	Embarcar(ctx context.Context, salidaID int64, ventaID string, asiento int, hechoPor string, ahora time.Time) error
}

// largoMaximoDelCodigo corta lo que no puede ser un código antes de buscarlo en la base.
const largoMaximoDelCodigo = 64

type Escaneos struct {
	embarcador Embarcador
	ahora      func() time.Time
}

func NuevosEscaneos(embarcador Embarcador, ahora func() time.Time) *Escaneos {
	return &Escaneos{embarcador: embarcador, ahora: ahora}
}

// Escanear lee el código de un boleto y lo embarca en la salida abierta. Por ahora el código es
// «<venta>:<asiento>»; cuando el boleto traiga su QR firmado (HU10), la firma se verifica aquí, antes
// de tocar la base, y un QR alterado se rechaza igual que uno mal escrito.
func (e *Escaneos) Escanear(ctx context.Context, salidaID int64, codigo, hechoPor string) error {
	ventaID, asiento, err := leerCodigo(codigo)
	if err != nil {
		return err
	}
	return e.embarcador.Embarcar(ctx, salidaID, ventaID, asiento, hechoPor, e.ahora())
}

func leerCodigo(codigo string) (ventaID string, asiento int, err error) {
	codigo = strings.TrimSpace(codigo)
	ventaID, numero, hay := strings.Cut(codigo, ":")
	if !hay || ventaID == "" || len(codigo) > largoMaximoDelCodigo {
		return "", 0, dominio.ErrCodigoInvalido
	}
	asiento, err = strconv.Atoi(numero)
	// El número se escribe en su forma simple: «03» o «+3» no son un código que Puriy haya emitido.
	if err != nil || asiento < 1 || strconv.Itoa(asiento) != numero {
		return "", 0, dominio.ErrCodigoInvalido
	}
	return ventaID, asiento, nil
}
