// Package aplicacion emite el comprobante electrónico de cada venta y la nota de crédito de cada
// anulación.
package aplicacion

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/andr2116d/puriy/backend/internal/comprobante/dominio"
)

var (
	ErrVentaNoExiste = errors.New("la venta no existe")
	// ErrSinComprobante avisa que la venta todavía no tiene su comprobante emitido; la anulación
	// vuelve a la cola hasta que lo tenga.
	ErrSinComprobante = errors.New("la venta todavía no tiene su comprobante emitido")
)

// Venta es lo que el comprobante necesita de una venta, con los datos de las personas cifrados.
type Venta struct {
	ID       string
	Origen   string
	Destino  string
	Contacto []byte
	Asientos []Asiento
}

// Asiento es un asiento vendido, en orden de número.
type Asiento struct {
	Numero         int
	PrecioCentimos int
	Datos          []byte
}

type Repositorio interface {
	Venta(ctx context.Context, ventaID string) (Venta, error)
	// Reservar deja el comprobante de la venta en emisión con el siguiente número de la serie, en
	// una sola transacción. Si la venta ya tenía uno de ese tipo, lo devuelve sin tocar la serie.
	Reservar(ctx context.Context, ventaID string, tipo dominio.Tipo, serie string, ahora time.Time) (dominio.Comprobante, error)
	// Comprobante devuelve la boleta o la factura de la venta, o ErrSinComprobante.
	Comprobante(ctx context.Context, ventaID string) (dominio.Comprobante, error)
	MarcarEmitido(ctx context.Context, id string, claves dominio.Claves, ahora time.Time) error
}

type Descifrador interface {
	Descifrar(ctx context.Context, datos []byte) ([]byte, error)
}

// Proveedor es el proveedor autorizado por SUNAT. Recibir dos veces el mismo comprobante no debe
// emitir otro: el reintento manda la misma serie y el mismo número.
type Proveedor interface {
	Emitir(ctx context.Context, comprobante dominio.Comprobante) (dominio.Archivos, error)
}

type Almacen interface {
	Guardar(ctx context.Context, clave string, contenido []byte, tipoContenido string) error
}

type Emisor struct {
	repositorio Repositorio
	descifrador Descifrador
	proveedor   Proveedor
	almacen     Almacen
	ahora       func() time.Time
}

func NuevoEmisor(repositorio Repositorio, descifrador Descifrador, proveedor Proveedor, almacen Almacen, ahora func() time.Time) *Emisor {
	return &Emisor{repositorio: repositorio, descifrador: descifrador, proveedor: proveedor, almacen: almacen, ahora: ahora}
}

// Emitir emite la boleta o la factura de la venta. Si ya estaba emitida no hace nada, así el mismo
// evento puede llegar dos veces.
func (e *Emisor) Emitir(ctx context.Context, ventaID string) error {
	tipo, cliente, items, err := e.leer(ctx, ventaID)
	if err != nil {
		return err
	}
	comprobante, err := e.repositorio.Reservar(ctx, ventaID, tipo, dominio.SerieDe(tipo), e.ahora())
	if err != nil {
		return fmt.Errorf("reservar el número del comprobante: %w", err)
	}
	if comprobante.Estado == dominio.Emitido {
		return nil
	}
	comprobante.Cliente, comprobante.Items = cliente, items
	return e.enviar(ctx, comprobante)
}

// Anular emite la nota de crédito que anula el comprobante de la venta, en su misma serie y por su
// mismo total.
func (e *Emisor) Anular(ctx context.Context, ventaID, motivo string) error {
	original, err := e.repositorio.Comprobante(ctx, ventaID)
	if err != nil {
		return err
	}
	if original.Estado != dominio.Emitido {
		return ErrSinComprobante
	}
	_, cliente, items, err := e.leer(ctx, ventaID)
	if err != nil {
		return err
	}
	nota, err := e.repositorio.Reservar(ctx, ventaID, dominio.NotaCredito, original.Serie, e.ahora())
	if err != nil {
		return fmt.Errorf("reservar el número de la nota de crédito: %w", err)
	}
	if nota.Estado == dominio.Emitido {
		return nil
	}
	nota.Cliente, nota.Items, nota.Motivo = cliente, items, motivo
	nota.Anula = &dominio.Referencia{Tipo: original.Tipo, Serie: original.Serie, Numero: original.Numero}
	return e.enviar(ctx, nota)
}

// leer descifra lo justo para saber a quién va el comprobante y arma una línea por asiento.
func (e *Emisor) leer(ctx context.Context, ventaID string) (dominio.Tipo, dominio.Cliente, []dominio.Item, error) {
	venta, err := e.repositorio.Venta(ctx, ventaID)
	if err != nil {
		return "", dominio.Cliente{}, nil, err
	}
	if len(venta.Asientos) == 0 {
		return "", dominio.Cliente{}, nil, fmt.Errorf("la venta %s no tiene asientos", ventaID)
	}
	var contacto struct{ RUC string }
	if err := e.descifrar(ctx, venta.Contacto, &contacto); err != nil {
		return "", dominio.Cliente{}, nil, fmt.Errorf("leer el contacto: %w", err)
	}
	var primero dominio.Pasajero
	if err := e.descifrar(ctx, venta.Asientos[0].Datos, &primero); err != nil {
		return "", dominio.Cliente{}, nil, fmt.Errorf("leer el primer pasajero: %w", err)
	}
	items := make([]dominio.Item, len(venta.Asientos))
	for i, a := range venta.Asientos {
		items[i] = dominio.Item{Descripcion: fmt.Sprintf("Pasaje %s - %s, asiento %d", venta.Origen, venta.Destino, a.Numero), PrecioCentimos: a.PrecioCentimos}
	}
	tipo, cliente := dominio.Elegir(contacto.RUC, primero)
	return tipo, cliente, items, nil
}

func (e *Emisor) descifrar(ctx context.Context, cifrado []byte, destino any) error {
	datos, err := e.descifrador.Descifrar(ctx, cifrado)
	if err != nil {
		return err
	}
	return json.Unmarshal(datos, destino)
}

// enviar manda el comprobante al proveedor, guarda sus archivos y recién entonces lo da por
// emitido. Si algo falla queda en emisión con su número, y el reintento lo manda igual.
func (e *Emisor) enviar(ctx context.Context, comprobante dominio.Comprobante) error {
	archivos, err := e.proveedor.Emitir(ctx, comprobante)
	if err != nil {
		return fmt.Errorf("emitir %s con el proveedor: %w", comprobante.Codigo(), err)
	}
	claves := comprobante.Claves()
	for _, archivo := range []struct {
		clave, tipo string
		contenido   []byte
	}{
		{claves.PDF, "application/pdf", archivos.PDF},
		{claves.XML, "application/xml", archivos.XML},
		{claves.Constancia, "application/xml", archivos.Constancia},
	} {
		if err := e.almacen.Guardar(ctx, archivo.clave, archivo.contenido, archivo.tipo); err != nil {
			return fmt.Errorf("guardar %s: %w", archivo.clave, err)
		}
	}
	if err := e.repositorio.MarcarEmitido(ctx, comprobante.ID, claves, e.ahora()); err != nil {
		return fmt.Errorf("marcar %s como emitido: %w", comprobante.Codigo(), err)
	}
	return nil
}
