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
	"github.com/andr2116d/puriy/backend/internal/correo/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/correo/dominio"
)

var ahora = time.Date(2027, 1, 13, 15, 0, 0, 0, time.UTC)

type viajesEnMemoria struct{ venta boleto.Venta }

func (v viajesEnMemoria) Venta(context.Context, string) (boleto.Venta, error) { return v.venta, nil }

type ventasEnMemoria struct {
	datos      aplicacion.DatosDeVenta
	anotadas   map[string]bool
	soltadas   []string
	alReservar error
}

func (v *ventasEnMemoria) Datos(context.Context, string) (aplicacion.DatosDeVenta, error) {
	return v.datos, nil
}

func (v *ventasEnMemoria) Reservar(_ context.Context, ventaID string, _ time.Time) (bool, error) {
	if v.alReservar != nil {
		return false, v.alReservar
	}
	if v.anotadas[ventaID] {
		return false, nil
	}
	v.anotadas[ventaID] = true
	return true, nil
}

func (v *ventasEnMemoria) Soltar(_ context.Context, ventaID string) error {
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
