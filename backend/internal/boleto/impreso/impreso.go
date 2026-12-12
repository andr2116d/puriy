// Package impreso arma el PDF del boleto: los datos del viaje a la izquierda y el QR a la derecha.
package impreso

import (
	"fmt"
	"math"

	"github.com/skip2/go-qrcode"

	"github.com/andr2116d/puriy/backend/internal/boleto/dominio"
	"github.com/andr2116d/puriy/backend/internal/pdf"
	peru "github.com/andr2116d/puriy/backend/internal/peru/dominio"
)

// La hora del boleto es la de Lima, que no cambia en el año.

const (
	// ladoMaximoQR es lo más que mide el QR; con módulos de puntos enteros, suele medir algo menos.
	ladoMaximoQR = 200.0
	xQR          = 350.0
	// yQR es el borde de abajo del QR, a la altura de los datos del viaje y con margen blanco
	// alrededor para que el lector lo encuentre.
	yQR = 545.0
)

type Dibujante struct{}

// Dibujar falla si el contenido no entra en un QR, que no pasa con un boleto de Puriy.
func (Dibujante) Dibujar(b dominio.Boleto, qr string) ([]byte, error) {
	cuadros, err := cuadrosDelQR(qr)
	if err != nil {
		return nil, err
	}
	y := 790
	linea := func(saltar, tamano int, negrita bool, valor string) pdf.Texto {
		y -= saltar
		return pdf.Texto{X: 50, Y: y, Negrita: negrita, Tamano: tamano, Valor: valor}
	}
	textos := []pdf.Texto{
		linea(0, 20, true, "PURIY"),
		linea(22, 12, true, "BOLETO DE VIAJE"),
		linea(34, 10, false, "Código de compra"),
		linea(16, 14, true, b.Codigo),
		linea(30, 10, false, "Pasajero"),
		linea(16, 12, true, b.Pasajero()),
		linea(16, 10, false, b.TipoDocumento+" "+b.DocumentoVisible()),
		linea(30, 10, false, "Viaje"),
		linea(16, 12, true, b.Origen+" - "+b.Destino),
		linea(16, 10, false, "Sale el "+b.Sale.In(peru.Lima()).Format("02/01/2006 15:04")+" desde "+b.Terminal),
		linea(16, 10, true, "Presentarse en la terminal a las "+b.Presentarse().In(peru.Lima()).Format("15:04")),
		linea(30, 10, false, "Asiento"),
		linea(16, 12, true, fmt.Sprintf("Asiento %d, piso %d", b.Asiento, b.Piso)),
		linea(16, 10, false, "Servicio "+b.Servicio),
		linea(30, 10, false, "Precio"),
		linea(16, 12, true, fmt.Sprintf("S/ %d.%02d", b.PrecioCentimos/100, b.PrecioCentimos%100)),
	}
	textos = append(textos,
		pdf.Texto{X: int(xQR), Y: int(yQR) - 18, Tamano: 9, Valor: "El código se escanea al subir al bus"},
		pdf.Texto{X: int(xQR), Y: int(yQR) - 30, Tamano: 9, Valor: "y vale para un solo embarque."},
	)
	return pdf.Escribir(pdf.Pagina{Textos: textos, Cuadros: cuadros}), nil
}

// cuadrosDelQR dibuja un cuadro por cada tramo seguido de módulos negros de una fila. Cada módulo
// mide un número entero de puntos, así los bordes caen justo en la grilla del visor y no quedan
// líneas blancas entre módulos. La corrección media aguanta una mancha o un doblez en el papel sin
// que el código crezca demasiado.
func cuadrosDelQR(contenido string) ([]pdf.Cuadro, error) {
	codigo, err := qrcode.New(contenido, qrcode.Medium)
	if err != nil {
		return nil, fmt.Errorf("armar el QR del boleto: %w", err)
	}
	codigo.DisableBorder = true
	modulos := codigo.Bitmap()
	lado := math.Floor(ladoMaximoQR / float64(len(modulos)))
	alto := lado * float64(len(modulos))
	var cuadros []pdf.Cuadro
	for fila, columnas := range modulos {
		// El PDF mide desde abajo: la primera fila del código va arriba.
		y := yQR + alto - float64(fila+1)*lado
		for inicio := 0; inicio < len(columnas); inicio++ {
			if !columnas[inicio] {
				continue
			}
			fin := inicio
			for fin+1 < len(columnas) && columnas[fin+1] {
				fin++
			}
			cuadros = append(cuadros, pdf.Cuadro{X: xQR + float64(inicio)*lado, Y: y, Ancho: float64(fin-inicio+1) * lado, Alto: lado})
			inicio = fin
		}
	}
	return cuadros, nil
}
