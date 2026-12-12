// Package impreso arma el manifiesto en papel: un PDF para quien cierra el embarque.
package impreso

import (
	"fmt"
	"strconv"

	manifiesto "github.com/andr2116d/puriy/backend/internal/manifiesto/dominio"
	"github.com/andr2116d/puriy/backend/internal/pdf"
	peru "github.com/andr2116d/puriy/backend/internal/peru/dominio"
)

// filasPorPagina son las que caben en una hoja A4 con su encabezado, a 16 puntos una de otra.
const filasPorPagina = 38

// PDF imprime el manifiesto. Cada página repite el encabezado, así una hoja suelta se entiende sola.
// Un manifiesto sin embarcados sigue siendo un documento de una página que lo dice.
func PDF(m manifiesto.Manifiesto) []byte {
	total := max(1, (len(m.Filas)+filasPorPagina-1)/filasPorPagina)
	hojas := make([]pdf.Pagina, total)
	for i := range hojas {
		desde := i * filasPorPagina
		hasta := min(desde+filasPorPagina, len(m.Filas))
		hojas[i] = pdf.Pagina{Textos: hoja(m, i+1, total, m.Filas[desde:hasta])}
	}
	return pdf.Documento(hojas...)
}

func hoja(m manifiesto.Manifiesto, numero, total int, filas []manifiesto.Fila) []pdf.Texto {
	textos := []pdf.Texto{
		texto(50, 790, true, 16, "MANIFIESTO DE EMBARQUE"),
		texto(470, 790, false, 9, fmt.Sprintf("Página %d de %d", numero, total)),
		texto(50, 768, true, 11, fmt.Sprintf("Salida %d: %s", m.SalidaID, m.Ruta)),
		texto(50, 750, false, 10, "Sale: "+m.SaleEn.In(peru.Lima()).Format("02/01/2006 15:04")+" (hora de Lima)"),
		texto(50, 734, false, 10, fmt.Sprintf("Embarcados: %d", len(m.Filas))),
		texto(50, 704, true, 10, "Asiento"),
		texto(100, 704, true, 10, "Pasajero"),
		texto(300, 704, true, 10, "Documento"),
		texto(430, 704, true, 10, "Tramo"),
	}
	y := 686
	if len(m.Filas) == 0 {
		textos = append(textos, texto(50, y, false, 10, "Nadie embarcó en esta salida."))
	}
	for _, f := range filas {
		textos = append(textos,
			texto(50, y, false, 10, strconv.Itoa(f.Asiento)),
			texto(100, y, false, 10, f.Nombre),
			texto(300, y, false, 10, f.Documento),
			texto(430, y, false, 10, f.Tramo),
		)
		y -= 16
	}
	return textos
}

func texto(x, y int, negrita bool, tamano int, valor string) pdf.Texto {
	return pdf.Texto{X: x, Y: y, Negrita: negrita, Tamano: tamano, Valor: valor}
}
