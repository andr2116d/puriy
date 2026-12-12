package aplicacion

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

// Archivos encuentra la ruta en S3 del archivo pedido de una venta. Falla con
// dominio.ErrArchivoEnPreparacion si el archivo todavía no está.
type Archivos interface {
	// ArchivoDeCuenta falla con dominio.ErrArchivoNoExiste si la venta no es de la cuenta o no tiene
	// ese archivo.
	ArchivoDeCuenta(ctx context.Context, titular, codigo string, descarga dominio.Descarga) (string, error)
	// ArchivoDeCompra falla con dominio.ErrCompraNoEncontrada si no hay una venta con ese código y esa
	// huella del documento, y con dominio.ErrArchivoNoExiste si la venta no tiene ese archivo.
	ArchivoDeCompra(ctx context.Context, codigo string, huellaDocumento []byte, descarga dominio.Descarga) (string, error)
}

// Firmador arma el enlace con el que el navegador baja el archivo directo de S3, sin pasar por la API.
type Firmador interface {
	FirmarDescarga(ctx context.Context, clave, nombre string, vigencia time.Duration) (string, error)
}

// Descargas firma los enlaces para bajar el boleto o el comprobante de una venta, solo para quien la
// compró.
type Descargas struct {
	archivos  Archivos
	firmador  Firmador
	consultas *Consultas
}

// NuevasDescargas recibe las consultas de «Mis compras» porque quien no tiene cuenta baja sus
// archivos con el mismo código y documento con que busca su compra, y esos intentos también cuentan.
func NuevasDescargas(archivos Archivos, firmador Firmador, consultas *Consultas) *Descargas {
	return &Descargas{archivos: archivos, firmador: firmador, consultas: consultas}
}

// DeCuenta firma el enlace de un archivo de una venta de la cuenta. Un pedido que no puede existir no
// llega a la base.
func (d *Descargas) DeCuenta(ctx context.Context, usuarioID, codigo string, descarga dominio.Descarga) (string, error) {
	if codigo == "" || len(codigo) > maximoDeCodigo || !descarga.Valida() {
		return "", dominio.ErrArchivoNoExiste
	}
	clave, err := d.archivos.ArchivoDeCuenta(ctx, dominio.TitularDeCuenta(usuarioID), codigo, descarga)
	if err != nil {
		return "", fmt.Errorf("buscar el archivo de la cuenta: %w", err)
	}
	return d.firmar(ctx, clave, codigo, descarga)
}

// DeCompra firma el enlace de un archivo de la compra de quien no tiene cuenta. Una compra que no se
// encuentra cuenta como fallo de la conexión, igual que al buscarla.
func (d *Descargas) DeCompra(ctx context.Context, conexion string, consulta dominio.Consulta, descarga dominio.Descarga) (string, error) {
	if !descarga.Valida() {
		return "", dominio.ErrArchivoNoExiste
	}
	var enlace string
	err := d.consultas.intentar(ctx, conexion, consulta, func(codigo string, huella []byte) error {
		clave, err := d.archivos.ArchivoDeCompra(ctx, codigo, huella, descarga)
		if err != nil {
			return fmt.Errorf("buscar el archivo de la compra: %w", err)
		}
		enlace, err = d.firmar(ctx, clave, codigo, descarga)
		return err
	})
	return enlace, err
}

// firmar deja en el log la ruta del archivo, que solo tiene la venta y el asiento, y nunca el código
// de reserva: con él y el documento se encuentra la compra.
func (d *Descargas) firmar(ctx context.Context, clave, codigo string, descarga dominio.Descarga) (string, error) {
	enlace, err := d.firmador.FirmarDescarga(ctx, clave, descarga.Nombre(codigo), dominio.VigenciaDeDescarga)
	if err != nil {
		return "", fmt.Errorf("firmar la descarga de %s: %w", clave, err)
	}
	slog.InfoContext(ctx, "enlace de descarga firmado", "clave", clave)
	return enlace, nil
}
