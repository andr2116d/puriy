package dominio_test

import (
	"testing"

	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

func TestDescargaValida(t *testing.T) {
	pruebas := []struct {
		nombre   string
		descarga dominio.Descarga
		quiere   bool
	}{
		{nombre: "el boleto de un asiento", descarga: dominio.Descarga{Archivo: dominio.ArchivoBoleto, Asiento: 3}, quiere: true},
		{nombre: "el comprobante de la venta", descarga: dominio.Descarga{Archivo: dominio.ArchivoComprobante}, quiere: true},
		{nombre: "un boleto sin asiento", descarga: dominio.Descarga{Archivo: dominio.ArchivoBoleto}},
		{nombre: "un boleto de un asiento negativo", descarga: dominio.Descarga{Archivo: dominio.ArchivoBoleto, Asiento: -1}},
		{nombre: "un asiento que no cabe en la base", descarga: dominio.Descarga{Archivo: dominio.ArchivoBoleto, Asiento: 40000}},
		{nombre: "el comprobante con un asiento", descarga: dominio.Descarga{Archivo: dominio.ArchivoComprobante, Asiento: 3}},
		{nombre: "un archivo desconocido", descarga: dominio.Descarga{Asiento: 3}},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			if obtenido := p.descarga.Valida(); obtenido != p.quiere {
				t.Errorf("%+v.Valida() = %v, quiere %v", p.descarga, obtenido, p.quiere)
			}
		})
	}
}

func TestDescargaNombre(t *testing.T) {
	pruebas := []struct {
		nombre   string
		descarga dominio.Descarga
		quiere   string
	}{
		{nombre: "boleto", descarga: dominio.Descarga{Archivo: dominio.ArchivoBoleto, Asiento: 12}, quiere: "boleto-K7Q2MX-asiento-12.pdf"},
		{nombre: "comprobante", descarga: dominio.Descarga{Archivo: dominio.ArchivoComprobante}, quiere: "comprobante-K7Q2MX.pdf"},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			if obtenido := p.descarga.Nombre("K7Q2MX"); obtenido != p.quiere {
				t.Errorf("Nombre(%q) = %q, quiere %q", "K7Q2MX", obtenido, p.quiere)
			}
		})
	}
}
