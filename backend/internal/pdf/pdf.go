// Package pdf escribe documentos de una página A4 sin librerías: texto con las letras que todo visor
// trae y cuadros rellenos, como los módulos de un código QR. Así el archivo no lleva fuentes y
// pesa poco.
package pdf

import (
	"bytes"
	"fmt"
	"strings"
)

// Texto es una línea de la página: dónde va, con qué letra y qué dice. El origen está abajo a la
// izquierda y la página mide 595 por 842 puntos.
type Texto struct {
	X, Y    int
	Negrita bool
	Tamano  int
	Valor   string
}

// Cuadro es un rectángulo relleno en negro, medido en puntos desde abajo a la izquierda.
type Cuadro struct {
	X, Y, Ancho, Alto float64
}

type Pagina struct {
	Textos  []Texto
	Cuadros []Cuadro
}

// Escribir arma el PDF de una sola página.
func Escribir(p Pagina) []byte {
	return Documento(p)
}

// Documento arma un PDF con una página por cada una que recibe.
func Documento(paginas ...Pagina) []byte {
	// El número de cada objeto es su posición más uno: 1 catálogo, 2 páginas, 3 y 4 las letras, y
	// luego cada página seguida de su contenido.
	objetos := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica-Bold /Encoding /WinAnsiEncoding >>",
	}
	hijas := make([]string, 0, len(paginas))
	for i, p := range paginas {
		pagina := 5 + 2*i
		hijas = append(hijas, fmt.Sprintf("%d 0 R", pagina))
		objetos = append(objetos,
			fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 595 842] /Resources << /Font << /F1 3 0 R /F2 4 0 R >> >> /Contents %d 0 R >>", pagina+1),
			contenido(p),
		)
	}
	objetos[1] = fmt.Sprintf("<< /Type /Pages /Kids [%s] /Count %d >>", strings.Join(hijas, " "), len(paginas))

	var documento bytes.Buffer
	documento.WriteString("%PDF-1.4\n")
	posiciones := make([]int, len(objetos))
	for i, objeto := range objetos {
		posiciones[i] = documento.Len()
		fmt.Fprintf(&documento, "%d 0 obj\n%s\nendobj\n", i+1, objeto)
	}
	indice := documento.Len()
	fmt.Fprintf(&documento, "xref\n0 %d\n0000000000 65535 f \n", len(objetos)+1)
	for _, posicion := range posiciones {
		fmt.Fprintf(&documento, "%010d 00000 n \n", posicion)
	}
	fmt.Fprintf(&documento, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objetos)+1, indice)
	return documento.Bytes()
}

// contenido escribe lo que lleva una página: primero los textos y después los cuadros.
func contenido(p Pagina) string {
	var flujo bytes.Buffer
	for _, t := range p.Textos {
		letra := "F1"
		if t.Negrita {
			letra = "F2"
		}
		fmt.Fprintf(&flujo, "BT /%s %d Tf %d %d Td (%s) Tj ET\n", letra, t.Tamano, t.X, t.Y, cadena(t.Valor))
	}
	for _, c := range p.Cuadros {
		fmt.Fprintf(&flujo, "0 g %s %s %s %s re f\n", numero(c.X), numero(c.Y), numero(c.Ancho), numero(c.Alto))
	}
	return fmt.Sprintf("<< /Length %d >>\nstream\n%sendstream", flujo.Len(), flujo.String())
}

// numero escribe una medida sin ceros de más, como la lee cualquier visor.
func numero(valor float64) string {
	return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.2f", valor), "0"), ".")
}

// cadena pasa el texto a WinAnsi, que trae las tildes y la eñe en los mismos códigos que Latin-1,
// y escapa lo que PDF lee como fin de cadena.
func cadena(valor string) string {
	var salida strings.Builder
	for _, letra := range valor {
		switch {
		case letra == '(' || letra == ')' || letra == '\\':
			salida.WriteByte('\\')
			salida.WriteByte(byte(letra))
		case letra < 0x20 || (letra >= 0x7f && letra < 0xa0) || letra > 0xff:
			salida.WriteByte('?')
		default:
			salida.WriteByte(byte(letra))
		}
	}
	return salida.String()
}
