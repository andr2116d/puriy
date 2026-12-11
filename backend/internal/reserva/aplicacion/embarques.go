package aplicacion

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	boletodominio "github.com/andr2116d/puriy/backend/internal/boleto/dominio"
	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

// Embarcador marca como embarcado el boleto de una venta y su asiento en una salida. Falla con el
// motivo del rechazo: el boleto no existe, es de otra salida, está anulado o ya se usó.
type Embarcador interface {
	Embarcar(ctx context.Context, salidaID int64, ventaID string, asiento int, hechoPor string, ahora time.Time) error
}

// Verificador comprueba que la firma de un QR la hizo la llave de Puriy para ese mensaje.
type Verificador interface {
	Verificar(ctx context.Context, mensaje, firma []byte) (valida bool, err error)
}

type Escaneos struct {
	embarcador  Embarcador
	verificador Verificador
	ahora       func() time.Time
}

func NuevosEscaneos(embarcador Embarcador, verificador Verificador, ahora func() time.Time) *Escaneos {
	return &Escaneos{embarcador: embarcador, verificador: verificador, ahora: ahora}
}

// Escanear lee el QR de un boleto, verifica su firma y lo embarca en la salida abierta. La firma se
// verifica antes de tocar la base: un QR alterado se rechaza igual que uno mal escrito.
func (e *Escaneos) Escanear(ctx context.Context, salidaID int64, codigo, hechoPor string) error {
	identificador, firma, err := boletodominio.LeerQR(codigo)
	if err != nil {
		return dominio.ErrCodigoInvalido
	}
	valida, err := e.verificador.Verificar(ctx, []byte(identificador), firma)
	if err != nil {
		return fmt.Errorf("verificar la firma del boleto: %w", err)
	}
	if !valida {
		return dominio.ErrCodigoInvalido
	}
	ventaID, asiento, err := leerCodigo(identificador)
	if err != nil {
		return err
	}
	return e.embarcador.Embarcar(ctx, salidaID, ventaID, asiento, hechoPor, e.ahora())
}

func leerCodigo(codigo string) (ventaID string, asiento int, err error) {
	ventaID, numero, hay := strings.Cut(codigo, ":")
	if !hay || ventaID == "" {
		return "", 0, dominio.ErrCodigoInvalido
	}
	asiento, err = strconv.Atoi(numero)
	// El número se escribe en su forma simple: «03» o «+3» no son un código que Puriy haya emitido.
	if err != nil || asiento < 1 || strconv.Itoa(asiento) != numero {
		return "", 0, dominio.ErrCodigoInvalido
	}
	return ventaID, asiento, nil
}
