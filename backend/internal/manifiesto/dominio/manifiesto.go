// Package dominio describe el manifiesto de una salida: quiénes subieron y en qué asiento.
package dominio

import (
	"cmp"
	"slices"
	"time"
)

// EsperaParaCerrar es cuánto después de pasar por la última parada donde alguien sube se cierra el
// embarque: el agente termina de escanear a quien subió a última hora.
const EsperaParaCerrar = 10 * time.Minute

// Fila es un pasajero que embarcó. Los datos ya vienen descifrados: el manifiesto es para quien
// cierra el embarque y no se muestra a nadie más.
type Fila struct {
	Asiento   int
	Nombre    string
	Documento string
	Tramo     string
}

// Manifiesto es la lista de embarcados de una salida, en orden de asiento.
type Manifiesto struct {
	SalidaID int64
	Ruta     string
	SaleEn   time.Time
	Filas    []Fila
}

// Nuevo arma el manifiesto con las filas ordenadas por asiento, sin cambiar la lista recibida. Una
// salida sin embarcados da un manifiesto vacío, no un error.
func Nuevo(salidaID int64, ruta string, saleEn time.Time, filas []Fila) Manifiesto {
	ordenadas := slices.Clone(filas)
	slices.SortFunc(ordenadas, func(a, b Fila) int { return cmp.Compare(a.Asiento, b.Asiento) })
	return Manifiesto{SalidaID: salidaID, Ruta: ruta, SaleEn: saleEn, Filas: ordenadas}
}
