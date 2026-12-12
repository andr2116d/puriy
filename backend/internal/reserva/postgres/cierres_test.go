package postgres_test

import (
	"errors"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	manifiesto "github.com/andr2116d/puriy/backend/internal/manifiesto/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
	"github.com/andr2116d/puriy/backend/internal/reserva/postgres"
)

var _ manifiesto.Cierres = (*postgres.Repositorio)(nil)

// La salida de prueba parte de Lima a las 01:00 UTC del 11 de enero y pasa por Chiclayo, la última
// parada donde alguien sube, a las 07:00 UTC.
var pasaPorLaUltimaParada = time.Date(2027, 1, 11, 7, 0, 0, 0, time.UTC)

func TestSalidasPorCerrar(t *testing.T) {
	pool, repositorio, salida := conSalida(t)
	porCerrar := func(hasta time.Time, limite int) []int64 {
		t.Helper()
		salidas, err := repositorio.SalidasPorCerrar(t.Context(), hasta, limite)
		if err != nil {
			t.Fatalf("SalidasPorCerrar() = %v", err)
		}
		return salidas
	}

	t.Run("mientras el bus no pasa por la última parada donde se sube, no se cierra", func(t *testing.T) {
		if salidas := porCerrar(pasaPorLaUltimaParada.Add(-time.Minute), 10); len(salidas) != 0 {
			t.Errorf("SalidasPorCerrar() = %v, quiere ninguna", salidas)
		}
	})

	t.Run("pasada la última parada donde se sube, se cierra", func(t *testing.T) {
		if diff := cmp.Diff([]int64{salida}, porCerrar(pasaPorLaUltimaParada, 10)); diff != "" {
			t.Errorf("SalidasPorCerrar() (-quiere +obtenido):\n%s", diff)
		}
	})

	t.Run("devuelve primero la que salió antes y no más que el límite", func(t *testing.T) {
		var siguiente int64
		err := pool.QueryRow(t.Context(), `INSERT INTO salidas (ruta_id, bus_id, sale_en, llega_en)
			SELECT ruta_id, bus_id, '2027-01-11 13:00-05', '2027-01-12 05:00-05' FROM salidas WHERE id = $1 RETURNING id`, salida).Scan(&siguiente)
		if err != nil {
			t.Fatalf("crear otra salida: %v", err)
		}
		if diff := cmp.Diff([]int64{salida}, porCerrar(pasaPorLaUltimaParada.Add(48*time.Hour), 1)); diff != "" {
			t.Errorf("SalidasPorCerrar() (-quiere +obtenido):\n%s", diff)
		}
		if _, err := pool.Exec(t.Context(), "UPDATE salidas SET cancelada = true WHERE id = $1", siguiente); err != nil {
			t.Fatalf("cancelar la salida: %v", err)
		}
	})

	t.Run("una salida cancelada no se cierra", func(t *testing.T) {
		if diff := cmp.Diff([]int64{salida}, porCerrar(pasaPorLaUltimaParada.Add(48*time.Hour), 10)); diff != "" {
			t.Errorf("SalidasPorCerrar() (-quiere +obtenido):\n%s", diff)
		}
	})

	t.Run("una salida cerrada no se vuelve a cerrar", func(t *testing.T) {
		if err := repositorio.CerrarEmbarque(t.Context(), salida, pasaPorLaUltimaParada); err != nil {
			t.Fatalf("CerrarEmbarque() = %v", err)
		}
		if salidas := porCerrar(pasaPorLaUltimaParada.Add(48*time.Hour), 10); len(salidas) != 0 {
			t.Errorf("SalidasPorCerrar() = %v, quiere ninguna", salidas)
		}
	})
}

func TestCerrarEmbarque(t *testing.T) {
	pool, repositorio, salida := conSalida(t)
	venta := conVenta(t, pool, repositorio, salida, "ana", 1, "chr_1")
	if err := repositorio.CerrarEmbarque(t.Context(), salida, pasaPorLaUltimaParada); err != nil {
		t.Fatalf("CerrarEmbarque() = %v", err)
	}

	t.Run("cerrar otra vez no cambia la hora del cierre", func(t *testing.T) {
		if err := repositorio.CerrarEmbarque(t.Context(), salida, pasaPorLaUltimaParada.Add(time.Hour)); err != nil {
			t.Fatalf("CerrarEmbarque() otra vez = %v", err)
		}
		var cerrado time.Time
		if err := pool.QueryRow(t.Context(), "SELECT cerrado_en FROM cierres_de_embarque WHERE salida_id = $1", salida).Scan(&cerrado); err != nil {
			t.Fatalf("leer el cierre: %v", err)
		}
		if !cerrado.Equal(pasaPorLaUltimaParada) {
			t.Errorf("cerrado_en = %v, quiere %v", cerrado, pasaPorLaUltimaParada)
		}
	})

	t.Run("después del cierre nadie embarca", func(t *testing.T) {
		err := repositorio.Embarcar(t.Context(), salida, venta, 1, "agente-1", pasaPorLaUltimaParada)
		if !errors.Is(err, dominio.ErrEmbarqueCerrado) {
			t.Errorf("Embarcar() = %v, quiere %v", err, dominio.ErrEmbarqueCerrado)
		}
		if n := contarDe(t, pool, "SELECT count(*) FROM embarques WHERE venta_id = $1", venta); n != 0 {
			t.Errorf("embarques = %d, quiere 0", n)
		}
	})

	t.Run("el manifiesto queda pendiente hasta que se anota guardado", func(t *testing.T) {
		pendientes, err := repositorio.ManifiestosPendientes(t.Context(), 10)
		if err != nil {
			t.Fatalf("ManifiestosPendientes() = %v", err)
		}
		if diff := cmp.Diff([]int64{salida}, pendientes); diff != "" {
			t.Errorf("ManifiestosPendientes() (-quiere +obtenido):\n%s", diff)
		}
		if err := repositorio.ManifiestoGuardado(t.Context(), salida, pasaPorLaUltimaParada.Add(time.Minute)); err != nil {
			t.Fatalf("ManifiestoGuardado() = %v", err)
		}
		pendientes, err = repositorio.ManifiestosPendientes(t.Context(), 10)
		if err != nil || len(pendientes) != 0 {
			t.Errorf("ManifiestosPendientes() = %v, %v; quiere ninguno", pendientes, err)
		}
	})

	t.Run("una salida que no existe no se cierra", func(t *testing.T) {
		if err := repositorio.CerrarEmbarque(t.Context(), salida+100, pasaPorLaUltimaParada); err == nil {
			t.Error("CerrarEmbarque() = nil, quiere un error")
		}
	})
}
