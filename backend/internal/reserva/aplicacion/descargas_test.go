package aplicacion_test

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"github.com/andr2116d/puriy/backend/internal/reserva/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

type archivosEnMemoria struct {
	// claves son las de cada venta, por quien la puede ver y lo que se pide.
	claves  map[string]string
	pedidos int
	err     error
}

func llaveDeArchivo(quien string, d dominio.Descarga) string {
	return quien + " " + map[dominio.Archivo]string{dominio.ArchivoBoleto: "boleto", dominio.ArchivoComprobante: "comprobante"}[d.Archivo] + " " + strconv.Itoa(d.Asiento)
}

func (a *archivosEnMemoria) buscar(quien string, d dominio.Descarga, sinVenta error) (string, error) {
	a.pedidos++
	if a.err != nil {
		return "", a.err
	}
	clave, ok := a.claves[llaveDeArchivo(quien, d)]
	if !ok {
		return "", sinVenta
	}
	return clave, nil
}

func (a *archivosEnMemoria) ArchivoDeCuenta(_ context.Context, titular, codigo string, d dominio.Descarga) (string, error) {
	return a.buscar(titular+" "+codigo, d, dominio.ErrArchivoNoExiste)
}

func (a *archivosEnMemoria) ArchivoDeCompra(_ context.Context, codigo string, huella []byte, d dominio.Descarga) (string, error) {
	return a.buscar(codigo+" "+string(huella), d, dominio.ErrCompraNoEncontrada)
}

type firma struct {
	clave, nombre string
	vigencia      time.Duration
}

type firmadorEnMemoria struct {
	firmadas []firma
	err      error
}

func (f *firmadorEnMemoria) FirmarDescarga(_ context.Context, clave, nombre string, vigencia time.Duration) (string, error) {
	if f.err != nil {
		return "", f.err
	}
	f.firmadas = append(f.firmadas, firma{clave: clave, nombre: nombre, vigencia: vigencia})
	return "https://documentos.s3/" + clave + "?firma", nil
}

var (
	boleto3     = dominio.Descarga{Archivo: dominio.ArchivoBoleto, Asiento: 3}
	comprobante = dominio.Descarga{Archivo: dominio.ArchivoComprobante}
)

func TestDescargarDeLaCuenta(t *testing.T) {
	nuevas := func() (*aplicacion.Descargas, *archivosEnMemoria, *firmadorEnMemoria) {
		archivos := &archivosEnMemoria{claves: map[string]string{
			llaveDeArchivo("cuenta:ana K7Q2MP", boleto3):     "boletos/venta-1/3.pdf",
			llaveDeArchivo("cuenta:ana K7Q2MP", comprobante): "ventas/venta-1/B001-7.pdf",
		}}
		firmador := &firmadorEnMemoria{}
		return aplicacion.NuevasDescargas(archivos, firmador, nil), archivos, firmador
	}

	t.Run("firma un enlace de 15 minutos solo para el boleto pedido", func(t *testing.T) {
		descargas, _, firmador := nuevas()

		enlace, err := descargas.DeCuenta(t.Context(), "ana", "K7Q2MP", boleto3)

		if err != nil || enlace != "https://documentos.s3/boletos/venta-1/3.pdf?firma" {
			t.Fatalf("DeCuenta() = (%q, %v), quiere el enlace del boleto", enlace, err)
		}
		quiere := []firma{{clave: "boletos/venta-1/3.pdf", nombre: "boleto-K7Q2MP-asiento-3.pdf", vigencia: 15 * time.Minute}}
		if diff := cmp.Diff(quiere, firmador.firmadas, cmp.AllowUnexported(firma{})); diff != "" {
			t.Errorf("firmadas (-quiere +obtenido):\n%s", diff)
		}
	})

	t.Run("firma el comprobante con su propio nombre", func(t *testing.T) {
		descargas, _, firmador := nuevas()

		if _, err := descargas.DeCuenta(t.Context(), "ana", "K7Q2MP", comprobante); err != nil {
			t.Fatalf("DeCuenta() = %v", err)
		}
		if len(firmador.firmadas) != 1 || firmador.firmadas[0].nombre != "comprobante-K7Q2MP.pdf" {
			t.Errorf("firmadas = %+v, quiere el comprobante", firmador.firmadas)
		}
	})

	t.Run("la venta de otra cuenta no existe", func(t *testing.T) {
		descargas, _, firmador := nuevas()

		_, err := descargas.DeCuenta(t.Context(), "luis", "K7Q2MP", boleto3)

		if !errors.Is(err, dominio.ErrArchivoNoExiste) || len(firmador.firmadas) != 0 {
			t.Errorf("DeCuenta() = %v con %d firmas, quiere %v sin firmar", err, len(firmador.firmadas), dominio.ErrArchivoNoExiste)
		}
	})

	t.Run("lo que se está preparando no se firma", func(t *testing.T) {
		descargas, archivos, firmador := nuevas()
		archivos.err = dominio.ErrArchivoEnPreparacion

		_, err := descargas.DeCuenta(t.Context(), "ana", "K7Q2MP", boleto3)

		if !errors.Is(err, dominio.ErrArchivoEnPreparacion) || len(firmador.firmadas) != 0 {
			t.Errorf("DeCuenta() = %v, quiere %v sin firmar", err, dominio.ErrArchivoEnPreparacion)
		}
	})

	pedidosQueNoLleganALaBase := []struct {
		nombre   string
		codigo   string
		descarga dominio.Descarga
	}{
		{nombre: "un código vacío", descarga: boleto3},
		{nombre: "un código enorme", codigo: strings.Repeat("K", 65), descarga: boleto3},
		{nombre: "un asiento que no puede existir", codigo: "K7Q2MP", descarga: dominio.Descarga{Archivo: dominio.ArchivoBoleto, Asiento: -1}},
	}
	for _, p := range pedidosQueNoLleganALaBase {
		t.Run(p.nombre+" no existe y no llega a la base", func(t *testing.T) {
			descargas, archivos, _ := nuevas()

			_, err := descargas.DeCuenta(t.Context(), "ana", p.codigo, p.descarga)

			if !errors.Is(err, dominio.ErrArchivoNoExiste) || archivos.pedidos != 0 {
				t.Errorf("DeCuenta() = %v con %d pedidos, quiere %v sin ir a la base", err, archivos.pedidos, dominio.ErrArchivoNoExiste)
			}
		})
	}

	t.Run("si S3 no firma lo dice", func(t *testing.T) {
		descargas, _, firmador := nuevas()
		firmador.err = errors.New("sin credenciales")

		if _, err := descargas.DeCuenta(t.Context(), "ana", "K7Q2MP", boleto3); err == nil || errors.Is(err, dominio.ErrArchivoNoExiste) {
			t.Errorf("DeCuenta() = %v, quiere el error de la firma", err)
		}
	})
}

func TestDescargarSinCuenta(t *testing.T) {
	nuevas := func() (*aplicacion.Descargas, *archivosEnMemoria, *intentosEnMemoria) {
		archivos := &archivosEnMemoria{claves: map[string]string{
			llaveDeArchivo("K7Q2MP huella:DNI 45678912", boleto3): "boletos/venta-1/3.pdf",
		}}
		intentos := &intentosEnMemoria{fallos: map[string]int{}, bloqueadas: map[string]bool{}}
		consultas := aplicacion.NuevasConsultas(&ventasEnMemoria{}, &huellasContadas{}, intentos)
		return aplicacion.NuevasDescargas(archivos, &firmadorEnMemoria{}, consultas), archivos, intentos
	}
	suya := dominio.Consulta{Codigo: "k7q2mp", TipoDocumento: "DNI", NumeroDocumento: "45678912"}

	t.Run("con el código y el documento de quien compró firma el boleto", func(t *testing.T) {
		descargas, _, intentos := nuevas()

		enlace, err := descargas.DeCompra(t.Context(), conexion, suya, boleto3)

		if err != nil || enlace != "https://documentos.s3/boletos/venta-1/3.pdf?firma" || intentos.fallos[conexion] != 0 {
			t.Errorf("DeCompra() = (%q, %v) con %d fallos, quiere el enlace sin fallos", enlace, err, intentos.fallos[conexion])
		}
	})

	t.Run("con otro documento no encuentra la compra y cuenta el fallo", func(t *testing.T) {
		descargas, _, intentos := nuevas()

		_, err := descargas.DeCompra(t.Context(), conexion, dominio.Consulta{Codigo: "K7Q2MP", TipoDocumento: "DNI", NumeroDocumento: "40000001"}, boleto3)

		if !errors.Is(err, dominio.ErrCompraNoEncontrada) || intentos.fallos[conexion] != 1 {
			t.Errorf("DeCompra() = %v con %d fallos, quiere %v y un fallo", err, intentos.fallos[conexion], dominio.ErrCompraNoEncontrada)
		}
	})

	t.Run("una conexión bloqueada no descarga", func(t *testing.T) {
		descargas, archivos, intentos := nuevas()
		intentos.bloqueadas[conexion] = true

		_, err := descargas.DeCompra(t.Context(), conexion, suya, boleto3)

		if !errors.Is(err, dominio.ErrDemasiadosIntentos) || archivos.pedidos != 0 {
			t.Errorf("DeCompra() = %v con %d pedidos, quiere %v sin buscar", err, archivos.pedidos, dominio.ErrDemasiadosIntentos)
		}
	})

	t.Run("un archivo que no puede existir no llega a la base", func(t *testing.T) {
		descargas, archivos, intentos := nuevas()

		_, err := descargas.DeCompra(t.Context(), conexion, suya, dominio.Descarga{Archivo: dominio.ArchivoComprobante, Asiento: 3})

		if !errors.Is(err, dominio.ErrArchivoNoExiste) || archivos.pedidos != 0 || intentos.fallos[conexion] != 0 {
			t.Errorf("DeCompra() = %v con %d pedidos y %d fallos, quiere %v sin buscar", err, archivos.pedidos, intentos.fallos[conexion], dominio.ErrArchivoNoExiste)
		}
	})
}
