package dominio_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/andr2116d/puriy/backend/internal/boleto/dominio"
)

func boleto() dominio.Boleto {
	return dominio.Boleto{
		VentaID: "0190f2a4-7b1e-7c3d-9a2f-3c4d5e6f7a8b", Codigo: "K7Q2MP", Asiento: 12, Piso: 1, Servicio: "Cama 160°",
		Nombres: "Ana María", Apellidos: "Quispe Rojas", TipoDocumento: "DNI", NumeroDocumento: "45678912",
		Origen: "Lima", Destino: "Trujillo", Terminal: "Terminal Lima Norte",
		Sale: time.Date(2027, 1, 10, 20, 0, 0, 0, time.FixedZone("Lima", -5*60*60)), PrecioCentimos: 4500,
	}
}

func TestBoleto(t *testing.T) {
	b := boleto()

	if obtenido := b.Identificador(); obtenido != "0190f2a4-7b1e-7c3d-9a2f-3c4d5e6f7a8b:12" {
		t.Errorf("Identificador() = %q, quiere la venta y el asiento", obtenido)
	}
	if obtenido := b.Clave(); obtenido != "boletos/0190f2a4-7b1e-7c3d-9a2f-3c4d5e6f7a8b/12.pdf" {
		t.Errorf("Clave() = %q, quiere una ruta fija por venta y asiento", obtenido)
	}
	if obtenido := b.Presentarse(); !obtenido.Equal(b.Sale.Add(-30 * time.Minute)) {
		t.Errorf("Presentarse() = %v, quiere 30 minutos antes de la salida", obtenido)
	}
	if obtenido := b.Pasajero(); obtenido != "Ana María Quispe Rojas" {
		t.Errorf("Pasajero() = %q", obtenido)
	}
}

func TestDocumentoVisible(t *testing.T) {
	pruebas := []struct {
		documento string
		quiere    string
	}{
		{documento: "45678912", quiere: "****8912"},
		{documento: "001234567", quiere: "*****4567"},
		{documento: "1234", quiere: "****"},
		{documento: "12", quiere: "**"},
		{documento: "", quiere: ""},
	}
	for _, p := range pruebas {
		t.Run(p.documento, func(t *testing.T) {
			b := boleto()
			b.NumeroDocumento = p.documento
			if obtenido := b.DocumentoVisible(); obtenido != p.quiere {
				t.Errorf("DocumentoVisible(%q) = %q, quiere %q", p.documento, obtenido, p.quiere)
			}
		})
	}
}

func TestQR(t *testing.T) {
	firma := []byte{0x30, 0x45, 0x02, 0x21, 0xff, 0x00, 0x7e}

	t.Run("lleva solo el identificador y la firma, y se lee igual", func(t *testing.T) {
		qr := dominio.ContenidoQR(boleto().Identificador(), firma)
		for _, dato := range []string{"Ana", "Quispe", "45678912", "@"} {
			if strings.Contains(qr, dato) {
				t.Errorf("el QR %q lleva el dato personal %q", qr, dato)
			}
		}
		identificador, leida, err := dominio.LeerQR(qr)
		if err != nil || identificador != boleto().Identificador() || string(leida) != string(firma) {
			t.Errorf("LeerQR(%q) = (%q, %x, %v)", qr, identificador, leida, err)
		}
	})

	pruebas := []struct {
		nombre string
		qr     string
	}{
		{nombre: "sin firma, como los códigos de antes", qr: "0190f2a4-7b1e-7c3d-9a2f-3c4d5e6f7a8b:12"},
		{nombre: "con la firma vacía", qr: "0190f2a4-7b1e-7c3d-9a2f-3c4d5e6f7a8b:12."},
		{nombre: "sin identificador", qr: ".MEUCIQ"},
		{nombre: "con la firma que no es base64", qr: "0190f2a4-7b1e-7c3d-9a2f-3c4d5e6f7a8b:12.$$$"},
		{nombre: "demasiado largo para ser un boleto", qr: strings.Repeat("a", 300) + ".MEUCIQ"},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			if _, _, err := dominio.LeerQR(p.qr); !errors.Is(err, dominio.ErrQRInvalido) {
				t.Errorf("LeerQR(%q) = %v, quiere %v", p.qr, err, dominio.ErrQRInvalido)
			}
		})
	}
}
