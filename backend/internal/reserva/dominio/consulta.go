package dominio

import (
	"errors"
	"regexp"
	"time"

	persona "github.com/andr2116d/puriy/backend/internal/persona/dominio"
)

// ErrCompraNoEncontrada no dice si falló el código o el documento, así nadie confirma uno de los dos
// probando.
var ErrCompraNoEncontrada = errors.New("no hay una compra con ese código y documento")

// Una conexión que falla MaximoIntentosFallidos veces en VentanaDeIntentos espera BloqueoPorIntentos
// para volver a buscar, así nadie prueba códigos y documentos al azar hasta dar con una compra.
const (
	MaximoIntentosFallidos = 10
	VentanaDeIntentos      = time.Hour
	BloqueoPorIntentos     = 15 * time.Minute
)

var ErrDemasiadosIntentos = errors.New("demasiados intentos fallidos desde esta conexión")

var formatoCodigo = regexp.MustCompile(`^[A-Z0-9]{6}$`)

// CodigoValido dice si el texto tiene la forma de un código de reserva.
func CodigoValido(codigo string) bool { return formatoCodigo.MatchString(codigo) }

// Consulta es lo que da quien compró sin cuenta para encontrar su compra: el código de reserva y el
// documento que escribió al comprar.
type Consulta struct {
	Codigo          string
	TipoDocumento   string
	NumeroDocumento string
}

// Normalizada deja la consulta escrita igual que al comprar, así el mismo documento da la misma
// huella.
func (c Consulta) Normalizada() Consulta {
	return Consulta{
		Codigo:          NormalizarDocumento(c.Codigo),
		TipoDocumento:   NormalizarDocumento(c.TipoDocumento),
		NumeroDocumento: NormalizarDocumento(c.NumeroDocumento),
	}
}

// Valida revisa la forma antes de buscar, porque calcular una huella cuesta un pedido a KMS.
func (c Consulta) Valida() bool {
	return CodigoValido(c.Codigo) && persona.DocumentoValido(c.TipoDocumento, c.NumeroDocumento)
}

// CompraHecha es lo que se muestra de una venta en «Mis compras». No lleva datos personales: quien
// conoce el código y el documento ya los tiene.
type CompraHecha struct {
	Codigo        string
	Origen        string
	Destino       string
	SaleEn        time.Time
	Asientos      []int
	TotalCentimos int64
	Anulada       bool
	Documentos    Documentos
}
