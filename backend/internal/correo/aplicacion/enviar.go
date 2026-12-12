// Package aplicacion manda a quien compró el correo con los boletos y el comprobante de su venta.
package aplicacion

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	boleto "github.com/andr2116d/puriy/backend/internal/boleto/aplicacion"
	boletodominio "github.com/andr2116d/puriy/backend/internal/boleto/dominio"
	"github.com/andr2116d/puriy/backend/internal/correo/dominio"
)

const tipoPDF = "application/pdf"

var (
	ErrVentaNoExiste = errors.New("la venta no existe")
	// ErrSinCorreo avisa que el contacto de la venta no tiene a quién mandar.
	ErrSinCorreo = errors.New("el contacto de la venta no tiene correo")
	// ErrCorreoRechazado avisa que SES no aceptó el destinatario, por ejemplo una dirección sin
	// verificar mientras la cuenta está en el sandbox: reintentar no cambia nada.
	ErrCorreoRechazado = errors.New("SES rechazó el correo")
)

// Viajes lee el viaje de la venta y sus asientos vendidos; lo cumple el repositorio de boletos.
type Viajes interface {
	Venta(ctx context.Context, ventaID string) (boleto.Venta, error)
}

// ComprobanteDeVenta es la boleta o la factura de la venta y la ruta de su PDF.
type ComprobanteDeVenta struct {
	Tipo    string
	Codigo  string
	PDF     string
	Emitido bool
}

// DatosDeVenta es lo que el correo necesita de la venta además del viaje: el contacto cifrado y el
// comprobante.
type DatosDeVenta struct {
	Contacto    []byte
	Comprobante ComprobanteDeVenta
}

// DatosDeAnulacion es lo que necesita el correo que avisa una anulación: el contacto cifrado, el viaje
// con su devolución y la nota de crédito.
type DatosDeAnulacion struct {
	Contacto  []byte
	Anulacion dominio.Anulacion
	Nota      ComprobanteDeVenta
}

// Aviso es cada correo que una venta puede recibir. Cada uno sale una sola vez.
type Aviso int

const (
	AvisoDeVenta Aviso = iota + 1
	AvisoDeAnulacion
)

type Ventas interface {
	// Datos falla con ErrVentaNoExiste si no hay una venta con ese id.
	Datos(ctx context.Context, ventaID string) (DatosDeVenta, error)
	// DatosDeAnulacion falla con ErrVentaNoExiste si no hay una venta anulada con ese id.
	DatosDeAnulacion(ctx context.Context, ventaID string) (DatosDeAnulacion, error)
	// Reservar anota que ese correo de la venta se va a mandar. Devuelve false si ya estaba anotado.
	Reservar(ctx context.Context, aviso Aviso, ventaID string, ahora time.Time) (bool, error)
	// Soltar borra la anotación, para que un reintento lo vuelva a mandar.
	Soltar(ctx context.Context, aviso Aviso, ventaID string) error
}

type Descifrador interface {
	Descifrar(ctx context.Context, datos []byte) ([]byte, error)
}

type Archivos interface {
	Leer(ctx context.Context, clave string) ([]byte, error)
}

type Cartero interface {
	// Mandar falla con ErrCorreoRechazado si SES no acepta el destinatario.
	Mandar(ctx context.Context, correo dominio.Correo) error
}

type Envio struct {
	viajes      Viajes
	ventas      Ventas
	descifrador Descifrador
	archivos    Archivos
	cartero     Cartero
	ahora       func() time.Time
}

func NuevoEnvio(viajes Viajes, ventas Ventas, descifrador Descifrador, archivos Archivos, cartero Cartero, ahora func() time.Time) *Envio {
	return &Envio{viajes: viajes, ventas: ventas, descifrador: descifrador, archivos: archivos, cartero: cartero, ahora: ahora}
}

// Enviar manda el correo cuando ya están los boletos de todos los pasajeros y el comprobante. Lo
// llaman BoletoGenerado y ComprobanteEmitido: el primero que llega encuentra al otro sin terminar y
// espera, y el segundo lo manda. La venta se anota antes de mandar, así un evento repetido no manda
// dos correos; si mandar falla, se suelta y el error vuelve para que la cola lo reintente.
func (e *Envio) Enviar(ctx context.Context, ventaID string) error {
	viaje, err := e.viajes.Venta(ctx, ventaID)
	if err != nil {
		return err
	}
	if len(viaje.Asientos) == 0 {
		slog.InfoContext(ctx, "venta sin asientos vendidos, no lleva correo", "ventaID", ventaID)
		return nil
	}
	for _, asiento := range viaje.Asientos {
		if !asiento.Generado {
			slog.InfoContext(ctx, "el correo espera los boletos que faltan", "ventaID", ventaID)
			return nil
		}
	}
	datos, err := e.ventas.Datos(ctx, ventaID)
	if err != nil {
		return err
	}
	if !datos.Comprobante.Emitido {
		slog.InfoContext(ctx, "el correo espera el comprobante", "ventaID", ventaID)
		return nil
	}
	return e.unaVez(ctx, AvisoDeVenta, ventaID, datos.Contacto, func(para string) error {
		return e.mandar(ctx, para, viaje, datos.Comprobante)
	})
}

// AvisarAnulacion manda el correo de una venta anulada con su nota de crédito. Lo llama
// ComprobanteEmitido, así el pasajero recibe todo en un solo correo.
func (e *Envio) AvisarAnulacion(ctx context.Context, ventaID string) error {
	datos, err := e.ventas.DatosDeAnulacion(ctx, ventaID)
	if err != nil {
		return err
	}
	if !datos.Nota.Emitido {
		slog.InfoContext(ctx, "el correo de la anulación espera la nota de crédito", "ventaID", ventaID)
		return nil
	}
	return e.unaVez(ctx, AvisoDeAnulacion, ventaID, datos.Contacto, func(para string) error {
		nota, err := e.adjuntar(ctx, datos.Nota)
		if err != nil {
			return err
		}
		return e.cartero.Mandar(ctx, dominio.DeLaAnulacion(para, datos.Anulacion, []dominio.Adjunto{nota}))
	})
}

// unaVez anota el aviso antes de mandarlo y lo suelta si falla, para que la cola lo reintente.
func (e *Envio) unaVez(ctx context.Context, aviso Aviso, ventaID string, contacto []byte, mandar func(para string) error) error {
	para, err := e.correoDelContacto(ctx, contacto)
	if err != nil {
		return err
	}
	reservada, err := e.ventas.Reservar(ctx, aviso, ventaID, e.ahora())
	if err != nil || !reservada {
		return err
	}
	err = mandar(para)
	if err == nil {
		return nil
	}
	if errSoltar := e.ventas.Soltar(ctx, aviso, ventaID); errSoltar != nil {
		return errors.Join(err, errSoltar)
	}
	// Un rechazo de SES no cambia con otro intento: la venta queda sin correo y el panel puede
	// volver a pedirlo cuando el correo se corrija.
	if errors.Is(err, ErrCorreoRechazado) {
		slog.WarnContext(ctx, "SES rechazó el correo de la venta", "ventaID", ventaID, "error", err)
		return nil
	}
	return err
}

func (e *Envio) correoDelContacto(ctx context.Context, cifrado []byte) (string, error) {
	texto, err := e.descifrador.Descifrar(ctx, cifrado)
	if err != nil {
		return "", fmt.Errorf("descifrar el contacto: %w", err)
	}
	var contacto struct{ Correo string }
	if err := json.Unmarshal(texto, &contacto); err != nil {
		return "", fmt.Errorf("leer el contacto: %w", err)
	}
	if contacto.Correo == "" {
		return "", ErrSinCorreo
	}
	return contacto.Correo, nil
}

func (e *Envio) mandar(ctx context.Context, para string, viaje boleto.Venta, comprobante ComprobanteDeVenta) error {
	boletos := make([]boletodominio.Boleto, 0, len(viaje.Asientos))
	adjuntos := make([]dominio.Adjunto, 0, len(viaje.Asientos)+1)
	for _, asiento := range viaje.Asientos {
		b, err := boleto.Armar(ctx, e.descifrador, viaje, asiento)
		if err != nil {
			return fmt.Errorf("armar el boleto del asiento %d: %w", asiento.Numero, err)
		}
		contenido, err := e.archivos.Leer(ctx, b.Clave())
		if err != nil {
			return fmt.Errorf("leer el boleto del asiento %d: %w", asiento.Numero, err)
		}
		boletos = append(boletos, b)
		adjuntos = append(adjuntos, dominio.Adjunto{Nombre: dominio.NombreDelBoleto(b.Asiento), Tipo: tipoPDF, Contenido: contenido})
	}
	adjunto, err := e.adjuntar(ctx, comprobante)
	if err != nil {
		return err
	}
	return e.cartero.Mandar(ctx, dominio.DeLaVenta(para, boletos, dominio.Comprobante{Tipo: comprobante.Tipo, Codigo: comprobante.Codigo}, append(adjuntos, adjunto)))
}

func (e *Envio) adjuntar(ctx context.Context, comprobante ComprobanteDeVenta) (dominio.Adjunto, error) {
	contenido, err := e.archivos.Leer(ctx, comprobante.PDF)
	if err != nil {
		return dominio.Adjunto{}, fmt.Errorf("leer el comprobante %s: %w", comprobante.Codigo, err)
	}
	nombre := dominio.NombreDelComprobante(dominio.Comprobante{Tipo: comprobante.Tipo, Codigo: comprobante.Codigo})
	return dominio.Adjunto{Nombre: nombre, Tipo: tipoPDF, Contenido: contenido}, nil
}
