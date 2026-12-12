package dominio

import (
	"errors"
	"fmt"
	"math"
	"time"
)

// VigenciaDeDescarga es lo que dura el enlace para bajar un archivo. Pasado ese tiempo S3 lo
// rechaza, así un enlace que quedó en un chat o en el historial ya no sirve.
const VigenciaDeDescarga = 15 * time.Minute

var (
	// ErrArchivoNoExiste responde igual cuando la venta no es de quien pide y cuando no tiene ese
	// archivo, así nadie descubre ventas ajenas probando.
	ErrArchivoNoExiste      = errors.New("ese archivo no existe")
	ErrArchivoEnPreparacion = errors.New("el archivo todavía se está preparando")
)

type Archivo int

const (
	ArchivoBoleto Archivo = iota + 1
	ArchivoComprobante
)

// Descarga es el archivo que se pide de una venta: el boleto de un asiento o su comprobante.
type Descarga struct {
	Archivo Archivo
	Asiento int
}

// Valida rechaza antes de ir a la base un asiento que no puede existir, como uno negativo o uno más
// grande de lo que guarda la base.
func (d Descarga) Valida() bool {
	switch d.Archivo {
	case ArchivoBoleto:
		return d.Asiento >= 1 && d.Asiento <= math.MaxInt16
	case ArchivoComprobante:
		return d.Asiento == 0
	default:
		return false
	}
}

// Nombre es con el que el archivo queda en el celular o la computadora de quien lo baja.
func (d Descarga) Nombre(codigo string) string {
	if d.Archivo == ArchivoComprobante {
		return fmt.Sprintf("comprobante-%s.pdf", codigo)
	}
	return fmt.Sprintf("boleto-%s-asiento-%d.pdf", codigo, d.Asiento)
}

// Documentos dice qué archivos de una venta ya se pueden bajar: el boleto de cada asiento llega
// unos segundos después del pago, y el comprobante cuando el proveedor lo acepta.
type Documentos struct {
	BoletosListos    []int
	ComprobanteListo bool
}
