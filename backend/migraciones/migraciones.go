// Package migraciones guarda los cambios de la base dentro del programa, así la imagen que migra
// lleva exactamente las migraciones de su versión.
package migraciones

import "embed"

// Archivos son las migraciones de goose, en orden por su número.
//
//go:embed *.sql
var Archivos embed.FS
