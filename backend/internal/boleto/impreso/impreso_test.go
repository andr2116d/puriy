package impreso_test

import (
	"bytes"
	"image"
	"image/color"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/qrcode"

	"github.com/andr2116d/puriy/backend/internal/boleto/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/boleto/dominio"
	"github.com/andr2116d/puriy/backend/internal/boleto/impreso"
)

var _ aplicacion.Dibujante = impreso.Dibujante{}

func boleto() dominio.Boleto {
	return dominio.Boleto{
		VentaID: "0190f2a4-7b1e-7c3d-9a2f-3c4d5e6f7a8b", Codigo: "K7Q2MP", Asiento: 12, Piso: 2, Servicio: "Cama 160°",
		Nombres: "Ana María", Apellidos: "Quispe Rojas", TipoDocumento: "DNI", NumeroDocumento: "45678912",
		Origen: "Lima", Destino: "Trujillo", Terminal: "Terminal Lima Norte",
		Sale: time.Date(2027, 1, 11, 1, 0, 0, 0, time.UTC), PrecioCentimos: 4550,
	}
}

// qr es lo que lleva un boleto de verdad: el identificador y una firma ECDSA en base64url.
const qr = "0190f2a4-7b1e-7c3d-9a2f-3c4d5e6f7a8b:12.MEUCIQDx4Jq0aWv9zL1n2Yk3o5p7r8s9t0u1v2w3x4y5z6A7BCDEFgIgS0m1N2o3P4q5R6s7T8u9V0w1X2y3Z4a5B6c7D8e9F0g1H2"

func dibujar(t *testing.T) string {
	t.Helper()
	documento, err := impreso.Dibujante{}.Dibujar(boleto(), qr)
	if err != nil {
		t.Fatalf("Dibujar() = %v", err)
	}
	if !bytes.HasPrefix(documento, []byte("%PDF-")) {
		t.Fatalf("Dibujar() no devolvió un PDF: %q", documento[:min(len(documento), 20)])
	}
	return string(documento)
}

func TestDibujarLosDatosDelViaje(t *testing.T) {
	documento := dibujar(t)
	for _, dato := range []string{
		"K7Q2MP", "Ana Mar\xeda Quispe Rojas", "DNI ****8912", "Lima - Trujillo", "Terminal Lima Norte",
		"10/01/2027 20:00", "19:30", "Asiento 12", "piso 2", "Cama 160\xb0", "S/ 45.50",
	} {
		if !strings.Contains(documento, dato) {
			t.Errorf("el boleto no dice %q", dato)
		}
	}
}

func TestDibujarSinElDocumentoCompleto(t *testing.T) {
	if documento := dibujar(t); strings.Contains(documento, "45678912") {
		t.Error("el boleto muestra el documento completo, quiere solo los últimos 4 dígitos")
	}
}

func TestDibujarUnQRQueSeLee(t *testing.T) {
	imagen := pintarCuadros(t, dibujar(t))

	bitmap, err := gozxing.NewBinaryBitmapFromImage(imagen)
	if err != nil {
		t.Fatalf("NewBinaryBitmapFromImage() = %v", err)
	}
	leido, err := qrcode.NewQRCodeReader().Decode(bitmap, map[gozxing.DecodeHintType]any{gozxing.DecodeHintType_PURE_BARCODE: true})
	if err != nil {
		t.Fatalf("el QR del boleto no se puede leer: %v", err)
	}
	if leido.GetText() != qr {
		t.Errorf("el QR dice %q, quiere %q", leido.GetText(), qr)
	}
}

func TestDibujarUnQRDemasiadoLargo(t *testing.T) {
	if _, err := (impreso.Dibujante{}).Dibujar(boleto(), strings.Repeat("a", 3000)); err == nil {
		t.Error("Dibujar() = nil, quiere un error: ese contenido no entra en un QR")
	}
}

var cuadro = regexp.MustCompile(`0 g ([0-9.]+) ([0-9.]+) ([0-9.]+) ([0-9.]+) re f`)

// pintarCuadros dibuja en una imagen, a 4 píxeles por punto, los cuadros negros del PDF.
func pintarCuadros(t *testing.T, documento string) image.Image {
	t.Helper()
	const escala = 4
	imagen := image.NewGray(image.Rect(0, 0, 595*escala, 842*escala))
	for i := range imagen.Pix {
		imagen.Pix[i] = 255
	}
	hallados := cuadro.FindAllStringSubmatch(documento, -1)
	if len(hallados) == 0 {
		t.Fatal("el boleto no tiene cuadros")
	}
	for _, c := range hallados {
		var v [4]float64
		for i := range v {
			v[i], _ = strconv.ParseFloat(c[i+1], 64)
		}
		x0, x1 := int(v[0]*escala+0.5), int((v[0]+v[2])*escala+0.5)
		y0, y1 := int((842-v[1]-v[3])*escala+0.5), int((842-v[1])*escala+0.5)
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				imagen.SetGray(x, y, color.Gray{})
			}
		}
	}
	return imagen
}
