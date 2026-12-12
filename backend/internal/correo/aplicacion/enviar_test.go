package aplicacion_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	boleto "github.com/andr2116d/puriy/backend/internal/boleto/aplicacion"
	caja "github.com/andr2116d/puriy/backend/internal/caja/dominio"
	"github.com/andr2116d/puriy/backend/internal/correo/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/correo/dominio"
)

var ahora = time.Date(2027, 1, 13, 15, 0, 0, 0, time.UTC)

type viajesEnMemoria struct{ venta boleto.Venta }

func (v viajesEnMemoria) Venta(context.Context, string) (boleto.Venta, error) { return v.venta, nil }

type ventasEnMemoria struct {
	datos      aplicacion.DatosDeVenta
	anulacion  aplicacion.DatosDeAnulacion
	anotadas   map[string]bool
	soltadas   []string
	alReservar error
}

func (v *ventasEnMemoria) Datos(context.Context, string) (aplicacion.DatosDeVenta, error) {
	return v.datos, nil
}

func (v *ventasEnMemoria) DatosDeAnulacion(context.Context, string) (aplicacion.DatosDeAnulacion, error) {
	return v.anulacion, nil
}

// claveDe separa los avisos de una venta: anotar uno no anota el otro.
func claveDe(aviso aplicacion.Aviso, ventaID string) string {
	if aviso == aplicacion.AvisoDeAnulacion {
		return "anulacion:" + ventaID
	}
	return ventaID
}

func (v *ventasEnMemoria) Reservar(_ context.Context, aviso aplicacion.Aviso, ventaID string, _ time.Time) (bool, error) {
	ventaID = claveDe(aviso, ventaID)
	if v.alReservar != nil {
		return false, v.alReservar
	}
	if v.anotadas[ventaID] {
		return false, nil
	}
	v.anotadas[ventaID] = true
	return true, nil
}

func (v *ventasEnMemoria) Soltar(_ context.Context, aviso aplicacion.Aviso, ventaID string) error {
	ventaID = claveDe(aviso, ventaID)
	delete(v.anotadas, ventaID)
	v.soltadas = append(v.soltadas, ventaID)
	return nil
}

// descifradorDePrueba devuelve los datos tal cual: en las pruebas no van cifrados.
type descifradorDePrueba struct{}

func (descifradorDePrueba) Descifrar(_ context.Context, datos []byte) ([]byte, error) {
	return datos, nil
}

type archivosEnMemoria map[string][]byte

func (a archivosEnMemoria) Leer(_ context.Context, clave string) ([]byte, error) {
	contenido, hay := a[clave]
	if !hay {
		return nil, errors.New("no existe " + clave)
	}
	return contenido, nil
}

type carteroDePrueba struct {
	mandados []dominio.Correo
	err      error
}

func (c *carteroDePrueba) Mandar(_ context.Context, correo dominio.Correo) error {
	if c.err != nil {
		return c.err
	}
	c.mandados = append(c.mandados, correo)
	return nil
}

func ventaConBoletos(generados ...bool) boleto.Venta {
	venta := boleto.Venta{ID: "v1", Codigo: "ABC234", Origen: "Trujillo", Destino: "Lima", Terminal: "Terminal Trujillo", Sale: ahora.Add(10 * time.Hour)}
	for i, generado := range generados {
		venta.Asientos = append(venta.Asientos, boleto.Asiento{
			Numero:   14 + i,
			Datos:    []byte(`{"TipoDocumento":"DNI","NumeroDocumento":"12345678","Nombres":"Ana","Apellidos":"Quispe"}`),
			Generado: generado,
		})
	}
	return venta
}

func datosEmitidos() aplicacion.DatosDeVenta {
	return aplicacion.DatosDeVenta{
		Contacto:    []byte(`{"Correo":"ana@correo.pe","Celular":"987654321"}`),
		Comprobante: aplicacion.ComprobanteDeVenta{Tipo: "boleta", Codigo: "B001-23", PDF: "ventas/v1/B001-23.pdf", Emitido: true},
	}
}

func archivosDeLaVenta() archivosEnMemoria {
	return archivosEnMemoria{
		"boletos/v1/14.pdf":     []byte("boleto 14"),
		"boletos/v1/15.pdf":     []byte("boleto 15"),
		"ventas/v1/B001-23.pdf": []byte("boleta"),
	}
}

type escenario struct {
	ventas  *ventasEnMemoria
	cartero *carteroDePrueba
	envio   *aplicacion.Envio
}

func armar(venta boleto.Venta, datos aplicacion.DatosDeVenta, archivos archivosEnMemoria) escenario {
	ventas := &ventasEnMemoria{datos: datos, anotadas: map[string]bool{}}
	cartero := &carteroDePrueba{}
	envio := aplicacion.NuevoEnvio(viajesEnMemoria{venta}, ventas, descifradorDePrueba{}, archivos, cartero, func() time.Time { return ahora })
	return escenario{ventas: ventas, cartero: cartero, envio: envio}
}

func TestEnviar(t *testing.T) {
	t.Run("con todos los boletos y el comprobante, manda un correo con los tres adjuntos", func(t *testing.T) {
		e := armar(ventaConBoletos(true, true), datosEmitidos(), archivosDeLaVenta())

		if err := e.envio.Enviar(t.Context(), "v1"); err != nil {
			t.Fatalf("Enviar() = %v", err)
		}
		if len(e.cartero.mandados) != 1 {
			t.Fatalf("correos mandados = %d, quiere 1", len(e.cartero.mandados))
		}
		correo := e.cartero.mandados[0]
		if correo.Para != "ana@correo.pe" || !strings.Contains(correo.Texto, "boleta B001-23") {
			t.Errorf("correo = %+v", correo)
		}
		var nombres []string
		for _, adjunto := range correo.Adjuntos {
			nombres = append(nombres, adjunto.Nombre)
		}
		if diff := cmp.Diff([]string{"boleto-asiento-14.pdf", "boleto-asiento-15.pdf", "boleta-B001-23.pdf"}, nombres); diff != "" {
			t.Errorf("adjuntos (-quiere +obtenido):\n%s", diff)
		}
	})

	t.Run("el mismo evento dos veces manda un solo correo", func(t *testing.T) {
		e := armar(ventaConBoletos(true), datosEmitidos(), archivosDeLaVenta())

		for range 2 {
			if err := e.envio.Enviar(t.Context(), "v1"); err != nil {
				t.Fatalf("Enviar() = %v", err)
			}
		}
		if len(e.cartero.mandados) != 1 {
			t.Errorf("correos mandados = %d, quiere 1", len(e.cartero.mandados))
		}
	})

	t.Run("si falta un boleto, espera sin mandar ni anotar nada", func(t *testing.T) {
		e := armar(ventaConBoletos(true, false), datosEmitidos(), archivosDeLaVenta())

		if err := e.envio.Enviar(t.Context(), "v1"); err != nil {
			t.Fatalf("Enviar() = %v", err)
		}
		if len(e.cartero.mandados) != 0 || len(e.ventas.anotadas) != 0 {
			t.Errorf("mandó %d y anotó %v, quiere esperar al boleto que falta", len(e.cartero.mandados), e.ventas.anotadas)
		}
	})

	t.Run("si el comprobante no se emitió, espera su aviso", func(t *testing.T) {
		datos := datosEmitidos()
		datos.Comprobante.Emitido = false
		e := armar(ventaConBoletos(true), datos, archivosDeLaVenta())

		if err := e.envio.Enviar(t.Context(), "v1"); err != nil {
			t.Fatalf("Enviar() = %v", err)
		}
		if len(e.cartero.mandados) != 0 {
			t.Errorf("correos mandados = %d, quiere 0", len(e.cartero.mandados))
		}
	})

	t.Run("una venta anulada, sin asientos vendidos, no recibe correo", func(t *testing.T) {
		e := armar(ventaConBoletos(), datosEmitidos(), archivosDeLaVenta())

		if err := e.envio.Enviar(t.Context(), "v1"); err != nil {
			t.Fatalf("Enviar() = %v", err)
		}
		if len(e.cartero.mandados) != 0 {
			t.Errorf("correos mandados = %d, quiere 0", len(e.cartero.mandados))
		}
	})

	t.Run("si SES falla, suelta la venta para que el reintento lo mande", func(t *testing.T) {
		e := armar(ventaConBoletos(true), datosEmitidos(), archivosDeLaVenta())
		e.cartero.err = errors.New("SES no responde")

		if err := e.envio.Enviar(t.Context(), "v1"); err == nil {
			t.Fatal("Enviar() = nil, quiere el error de SES")
		}
		if diff := cmp.Diff([]string{"v1"}, e.ventas.soltadas); diff != "" {
			t.Errorf("ventas soltadas (-quiere +obtenido):\n%s", diff)
		}
		e.cartero.err = nil
		if err := e.envio.Enviar(t.Context(), "v1"); err != nil || len(e.cartero.mandados) != 1 {
			t.Errorf("reintento = %v con %d correos, quiere uno", err, len(e.cartero.mandados))
		}
	})

	t.Run("si SES rechaza el destinatario, suelta la venta sin pedir otro intento", func(t *testing.T) {
		e := armar(ventaConBoletos(true), datosEmitidos(), archivosDeLaVenta())
		e.cartero.err = fmt.Errorf("%w: Email address is not verified.", aplicacion.ErrCorreoRechazado)

		if err := e.envio.Enviar(t.Context(), "v1"); err != nil {
			t.Errorf("Enviar() = %v, quiere nil: reintentar no cambia el rechazo", err)
		}
		if diff := cmp.Diff([]string{"v1"}, e.ventas.soltadas); diff != "" {
			t.Errorf("ventas soltadas (-quiere +obtenido):\n%s", diff)
		}
	})

	t.Run("si un archivo no está, suelta la venta y avisa el error", func(t *testing.T) {
		archivos := archivosDeLaVenta()
		delete(archivos, "ventas/v1/B001-23.pdf")
		e := armar(ventaConBoletos(true), datosEmitidos(), archivos)

		if err := e.envio.Enviar(t.Context(), "v1"); err == nil {
			t.Fatal("Enviar() = nil, quiere el error del archivo que falta")
		}
		if len(e.ventas.soltadas) != 1 || len(e.cartero.mandados) != 0 {
			t.Errorf("soltadas %v, mandados %d; quiere soltar sin mandar", e.ventas.soltadas, len(e.cartero.mandados))
		}
	})

	t.Run("sin correo en el contacto no anota la venta como enviada", func(t *testing.T) {
		datos := datosEmitidos()
		datos.Contacto = []byte(`{"Celular":"987654321"}`)
		e := armar(ventaConBoletos(true), datos, archivosDeLaVenta())

		if err := e.envio.Enviar(t.Context(), "v1"); err == nil {
			t.Fatal("Enviar() = nil, quiere un error: la venta no tiene a quién mandar")
		}
		if len(e.ventas.anotadas) != 0 {
			t.Errorf("anotadas = %v, quiere ninguna", e.ventas.anotadas)
		}
	})
}

func TestAvisarAnulacion(t *testing.T) {
	const notaPDF = "ventas/v1/B001-24.pdf"
	anulada := func(emitida bool) escenario {
		archivos := archivosDeLaVenta()
		archivos[notaPDF] = []byte("nota")
		e := armar(ventaConBoletos(), datosEmitidos(), archivos)
		e.ventas.anulacion = aplicacion.DatosDeAnulacion{
			Contacto:  []byte(`{"Correo":"ana@correo.pe"}`),
			Anulacion: dominio.Anulacion{Codigo: "ABC234", Origen: "Trujillo", Destino: "Lima", Sale: ahora, Asientos: []int{14}, MontoCentimos: 45_00, Medio: caja.EnLinea, Devuelto: true},
			Nota:      aplicacion.ComprobanteDeVenta{Tipo: "nota_credito", Codigo: "B001-24", PDF: notaPDF, Emitido: emitida},
		}
		return e
	}

	t.Run("manda un solo correo con el monto y la nota de crédito, aunque el evento se repita", func(t *testing.T) {
		e := anulada(true)
		e.ventas.anotadas["v1"] = true

		for range 2 {
			if err := e.envio.AvisarAnulacion(t.Context(), "v1"); err != nil {
				t.Fatalf("AvisarAnulacion() = %v", err)
			}
		}

		if len(e.cartero.mandados) != 1 {
			t.Fatalf("correos mandados = %d, quiere 1 aunque el de la compra ya salió", len(e.cartero.mandados))
		}
		correo := e.cartero.mandados[0]
		if correo.Para != "ana@correo.pe" || !strings.Contains(correo.Texto, "Devolvimos S/ 45.00") {
			t.Errorf("correo = %+v", correo)
		}
		if len(correo.Adjuntos) != 1 || correo.Adjuntos[0].Nombre != "nota_credito-B001-24.pdf" || string(correo.Adjuntos[0].Contenido) != "nota" {
			t.Errorf("adjuntos = %+v, quiere la nota de crédito", correo.Adjuntos)
		}
	})

	t.Run("sin la nota de crédito, espera su aviso", func(t *testing.T) {
		e := anulada(false)
		if err := e.envio.AvisarAnulacion(t.Context(), "v1"); err != nil || len(e.cartero.mandados) != 0 || len(e.ventas.anotadas) != 0 {
			t.Errorf("AvisarAnulacion() = %v, mandados %d, anotadas %v", err, len(e.cartero.mandados), e.ventas.anotadas)
		}
	})

	t.Run("si SES falla, suelta solo el aviso de la anulación y lo reintenta", func(t *testing.T) {
		e := anulada(true)
		e.cartero.err = errors.New("SES no responde")
		if err := e.envio.AvisarAnulacion(t.Context(), "v1"); err == nil {
			t.Fatal("AvisarAnulacion() = nil, quiere el error de SES")
		}
		if diff := cmp.Diff([]string{"anulacion:v1"}, e.ventas.soltadas); diff != "" {
			t.Errorf("soltadas (-quiere +obtenido):\n%s", diff)
		}
		e.cartero.err = nil
		if err := e.envio.AvisarAnulacion(t.Context(), "v1"); err != nil || len(e.cartero.mandados) != 1 {
			t.Errorf("reintento = %v con %d correos, quiere uno", err, len(e.cartero.mandados))
		}
	})
}
