package postgres_test

import (
	"fmt"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/andr2116d/puriy/backend/internal/reserva/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/reserva/postgres"
)

var _ aplicacion.Vinculos = (*postgres.Repositorio)(nil)

// venderSinCuenta deja una venta hecha desde un navegador con el contacto dado.
func venderSinCuenta(t *testing.T, r *postgres.Repositorio, salida int64, titular string, asiento int, correo, documento string) {
	t.Helper()
	compra, err := apartar(t, r, aplicacion.Pedido{SalidaID: salida, Tramo: limaTrujillo, Titular: titular, Asiento: asiento}, ahora)
	if err != nil {
		t.Fatalf("Apartar() = %v", err)
	}
	datos := aplicacion.ViajerosProtegidos{
		Pasajeros: []aplicacion.PasajeroProtegido{{Asiento: asiento, Huella: []byte(fmt.Sprintf("pasajero-%d", asiento)), Datos: []byte("cifrado")}},
		Contacto:  []byte("cifrado"), HuellaCorreo: []byte(correo), HuellaDocumento: []byte(documento),
	}
	if err := r.GuardarViajeros(t.Context(), compra, datos, ahora); err != nil {
		t.Fatalf("GuardarViajeros() = %v", err)
	}
	pago, _, err := r.Iniciar(t.Context(), compra.ID, titular, ahora)
	if err != nil {
		t.Fatalf("Iniciar() = %v", err)
	}
	if _, err := r.Confirmar(t.Context(), pago, fmt.Sprintf("chr_%d", asiento), ahora); err != nil {
		t.Fatalf("Confirmar() = %v", err)
	}
}

func titulares(t *testing.T, pool *pgxpool.Pool) map[string]int {
	t.Helper()
	filas, err := pool.Query(t.Context(), "SELECT titular, count(*) FROM ventas GROUP BY titular")
	if err != nil {
		t.Fatalf("leer las ventas: %v", err)
	}
	defer filas.Close()
	cuenta := make(map[string]int)
	for filas.Next() {
		var titular string
		var n int
		if err := filas.Scan(&titular, &n); err != nil {
			t.Fatalf("leer las ventas: %v", err)
		}
		cuenta[titular] = n
	}
	return cuenta
}

func TestPasarALaCuenta(t *testing.T) {
	pool, repositorio, salida := conSalida(t)
	venderSinCuenta(t, repositorio, salida, "navegador:a", 1, "ana@correo", "DNI 1")
	venderSinCuenta(t, repositorio, salida, "mostrador:luis", 2, "ana@correo", "DNI 1")
	venderSinCuenta(t, repositorio, salida, "navegador:c", 3, "ana@correo", "DNI 9")
	venderSinCuenta(t, repositorio, salida, "cuenta:sub-2", 4, "ana@correo", "DNI 1")

	t.Run("pasa a la cuenta la compra sin cuenta y la que cobró un agente, del mismo correo y documento", func(t *testing.T) {
		pasadas, err := repositorio.PasarALaCuenta(t.Context(), "cuenta:sub-1", []byte("ana@correo"), []byte("DNI 1"))
		if err != nil || pasadas != 2 {
			t.Errorf("PasarALaCuenta() = (%d, %v), quiere (2, nil)", pasadas, err)
		}
	})

	t.Run("el evento repetido no cambia nada", func(t *testing.T) {
		pasadas, err := repositorio.PasarALaCuenta(t.Context(), "cuenta:sub-1", []byte("ana@correo"), []byte("DNI 1"))
		if err != nil || pasadas != 0 {
			t.Errorf("PasarALaCuenta() otra vez = (%d, %v), quiere (0, nil)", pasadas, err)
		}
	})

	t.Run("no toca la compra con otro documento ni la que ya era de otra cuenta", func(t *testing.T) {
		quiere := map[string]int{"cuenta:sub-1": 2, "navegador:c": 1, "cuenta:sub-2": 1}
		obtenido := titulares(t, pool)
		for titular, n := range quiere {
			if obtenido[titular] != n {
				t.Errorf("ventas de %s = %d, quiere %d (todas: %v)", titular, obtenido[titular], n, obtenido)
			}
		}
	})
}

func TestPasarALaCuentaALaVez(t *testing.T) {
	pool, repositorio, salida := conSalida(t)
	venderSinCuenta(t, repositorio, salida, "navegador:a", 1, "ana@correo", "DNI 1")
	venderSinCuenta(t, repositorio, salida, "navegador:b", 2, "ana@correo", "DNI 1")
	var (
		wg      sync.WaitGroup
		mu      sync.Mutex
		pasadas int
	)
	for range 2 {
		wg.Go(func() {
			n, err := repositorio.PasarALaCuenta(t.Context(), "cuenta:sub-1", []byte("ana@correo"), []byte("DNI 1"))
			if err != nil {
				t.Errorf("PasarALaCuenta() = %v", err)
			}
			mu.Lock()
			defer mu.Unlock()
			pasadas += n
		})
	}
	wg.Wait()

	if pasadas != 2 || titulares(t, pool)["cuenta:sub-1"] != 2 {
		t.Errorf("dos eventos a la vez pasaron %d compras, quiere 2 en la cuenta", pasadas)
	}
}
