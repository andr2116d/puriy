package postgres_test

import (
	"errors"
	"fmt"
	"testing"

	"github.com/andr2116d/puriy/backend/internal/reserva/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
	"github.com/andr2116d/puriy/backend/internal/reserva/postgres"
)

var _ aplicacion.Archivos = (*postgres.Repositorio)(nil)

func TestArchivoDeCuenta(t *testing.T) {
	pool, repositorio, salida := conSalida(t)
	cuenta := dominio.TitularDeCuenta("cuenta-ana")
	venta := conVenta(t, pool, repositorio, salida, "ana", 1, "chr_1")
	aNombreDe(t, pool, venta, cuenta)
	codigo := codigoDeLaVenta(t, pool, venta)
	boleto := dominio.Descarga{Archivo: dominio.ArchivoBoleto, Asiento: 1}
	comprobante := dominio.Descarga{Archivo: dominio.ArchivoComprobante}
	pedir := func(t *testing.T, titular string, d dominio.Descarga) (string, error) {
		t.Helper()
		return repositorio.ArchivoDeCuenta(t.Context(), titular, codigo, d)
	}

	t.Run("el boleto que todavía se genera está en preparación", func(t *testing.T) {
		if _, err := pedir(t, cuenta, boleto); !errors.Is(err, dominio.ErrArchivoEnPreparacion) {
			t.Errorf("ArchivoDeCuenta() = %v, quiere %v", err, dominio.ErrArchivoEnPreparacion)
		}
	})

	t.Run("el comprobante todavía en emisión está en preparación", func(t *testing.T) {
		enEmision := conVenta(t, pool, repositorio, salida, "ana-2", 2, "chr_2")
		aNombreDe(t, pool, enEmision, cuenta)
		if _, err := pool.Exec(t.Context(), `INSERT INTO comprobantes (venta_id, tipo, serie, numero)
			VALUES ($1, 'boleta', 'B001', (SELECT coalesce(max(numero), 0) + 1 FROM comprobantes WHERE serie = 'B001'))`, enEmision); err != nil {
			t.Fatalf("guardar el comprobante en emisión: %v", err)
		}

		_, err := repositorio.ArchivoDeCuenta(t.Context(), cuenta, codigoDeLaVenta(t, pool, enEmision), comprobante)

		if !errors.Is(err, dominio.ErrArchivoEnPreparacion) {
			t.Errorf("ArchivoDeCuenta() = %v, quiere %v", err, dominio.ErrArchivoEnPreparacion)
		}
	})

	conBoleto(t, pool, venta, 1)
	conComprobanteEmitido(t, pool, venta)

	t.Run("da la ruta del boleto del asiento", func(t *testing.T) {
		clave, err := pedir(t, cuenta, boleto)
		if quiere := fmt.Sprintf("boletos/%s/1.pdf", venta); err != nil || clave != quiere {
			t.Errorf("ArchivoDeCuenta() = (%q, %v), quiere %q", clave, err, quiere)
		}
	})

	t.Run("da la ruta del PDF del comprobante y no la de su XML", func(t *testing.T) {
		clave, err := pedir(t, cuenta, comprobante)
		if quiere := "ventas/" + venta + "/B001-1.pdf"; err != nil || clave != quiere {
			t.Errorf("ArchivoDeCuenta() = (%q, %v), quiere %q", clave, err, quiere)
		}
	})

	t.Run("un asiento que no es de la venta no existe", func(t *testing.T) {
		if _, err := pedir(t, cuenta, dominio.Descarga{Archivo: dominio.ArchivoBoleto, Asiento: 2}); !errors.Is(err, dominio.ErrArchivoNoExiste) {
			t.Errorf("ArchivoDeCuenta() = %v, quiere %v", err, dominio.ErrArchivoNoExiste)
		}
	})

	t.Run("la venta de otra cuenta no existe", func(t *testing.T) {
		if _, err := pedir(t, dominio.TitularDeCuenta("cuenta-luis"), boleto); !errors.Is(err, dominio.ErrArchivoNoExiste) {
			t.Errorf("ArchivoDeCuenta() = %v, quiere %v", err, dominio.ErrArchivoNoExiste)
		}
	})

	t.Run("anulada, el boleto ya no existe y el comprobante sí", func(t *testing.T) {
		if _, err := repositorio.Anular(t.Context(), venta, "no viaja", "supervisor-1", ahora); err != nil {
			t.Fatalf("Anular() = %v", err)
		}

		if _, err := pedir(t, cuenta, boleto); !errors.Is(err, dominio.ErrArchivoNoExiste) {
			t.Errorf("boleto anulado = %v, quiere %v", err, dominio.ErrArchivoNoExiste)
		}
		if _, err := pedir(t, cuenta, comprobante); err != nil {
			t.Errorf("comprobante de la venta anulada = %v, quiere su ruta", err)
		}
	})
}

func TestArchivoDeCompra(t *testing.T) {
	pool, repositorio, salida := conSalida(t)
	venta := conVenta(t, pool, repositorio, salida, "navegador:ana", 1, "chr_1")
	codigo := codigoDeLaVenta(t, pool, venta)
	conBoleto(t, pool, venta, 1)
	boleto := dominio.Descarga{Archivo: dominio.ArchivoBoleto, Asiento: 1}

	t.Run("con la huella del documento de quien compró da la ruta", func(t *testing.T) {
		clave, err := repositorio.ArchivoDeCompra(t.Context(), codigo, []byte("documento-navegador:ana"), boleto)
		if err != nil || clave != fmt.Sprintf("boletos/%s/1.pdf", venta) {
			t.Errorf("ArchivoDeCompra() = (%q, %v), quiere la ruta del boleto", clave, err)
		}
	})

	t.Run("con otro documento no encuentra la compra", func(t *testing.T) {
		if _, err := repositorio.ArchivoDeCompra(t.Context(), codigo, []byte("documento-de-otra"), boleto); !errors.Is(err, dominio.ErrCompraNoEncontrada) {
			t.Errorf("ArchivoDeCompra() = %v, quiere %v", err, dominio.ErrCompraNoEncontrada)
		}
	})
}
