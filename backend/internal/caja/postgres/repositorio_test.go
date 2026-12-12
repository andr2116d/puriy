package postgres_test

import (
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/andr2116d/puriy/backend/internal/basedatos/basedatosprueba"
	"github.com/andr2116d/puriy/backend/internal/caja/dominio"
	"github.com/andr2116d/puriy/backend/internal/caja/postgres"
)

var ahora = time.Date(2027, 1, 10, 13, 0, 0, 0, time.UTC)

func conTerminal(t *testing.T) (*pgxpool.Pool, *postgres.Repositorio, int64) {
	t.Helper()
	pool := basedatosprueba.Migrada(t).API
	var terminal int64
	err := pool.QueryRow(t.Context(), "INSERT INTO terminales (nombre, ciudad) VALUES ('Terminal Trujillo', 'Trujillo') RETURNING id").Scan(&terminal)
	if err != nil {
		t.Fatalf("crear la terminal: %v", err)
	}
	return pool, postgres.NuevoRepositorio(pool), terminal
}

func TestAbrir(t *testing.T) {
	_, repositorio, terminal := conTerminal(t)

	t.Run("sin abrir no hay caja", func(t *testing.T) {
		if _, err := repositorio.Abierta(t.Context(), "luis"); !errors.Is(err, dominio.ErrSinCaja) {
			t.Errorf("Abierta() = %v, quiere %v", err, dominio.ErrSinCaja)
		}
	})

	t.Run("abrir dos veces a la vez deja una sola caja", func(t *testing.T) {
		var (
			wg       sync.WaitGroup
			mu       sync.Mutex
			abiertas int
		)
		for range 5 {
			wg.Go(func() {
				err := repositorio.Abrir(t.Context(), "luis", terminal, 100_00, ahora)
				mu.Lock()
				defer mu.Unlock()
				if err == nil {
					abiertas++
				} else if !errors.Is(err, dominio.ErrCajaAbierta) {
					t.Errorf("Abrir() = %v, quiere %v", err, dominio.ErrCajaAbierta)
				}
			})
		}
		wg.Wait()
		if abiertas != 1 {
			t.Errorf("cajas abiertas = %d, quiere 1", abiertas)
		}
	})

	t.Run("la caja dice su terminal y con cuánto empezó", func(t *testing.T) {
		caja, err := repositorio.Abierta(t.Context(), "luis")
		if err != nil {
			t.Fatalf("Abierta() = %v", err)
		}
		lugar := dominio.Lugar{ID: terminal, Nombre: "Terminal Trujillo", Ciudad: "Trujillo"}
		if caja.Lugar != lugar || caja.InicialCentimos != 100_00 || !caja.AbiertaEn.Equal(ahora) {
			t.Errorf("Abierta() = %+v", caja)
		}
		lugares, err := repositorio.Lugares(t.Context())
		if err != nil || len(lugares) != 1 || lugares[0] != lugar {
			t.Errorf("Lugares() = (%+v, %v)", lugares, err)
		}
	})

	t.Run("no abre en una terminal que no existe", func(t *testing.T) {
		if err := repositorio.Abrir(t.Context(), "rosa", 999, 0, ahora); !errors.Is(err, dominio.ErrTerminalNoExiste) {
			t.Errorf("Abrir() = %v, quiere %v", err, dominio.ErrTerminalNoExiste)
		}
	})
}

func TestCerrar(t *testing.T) {
	pool, repositorio, terminal := conTerminal(t)
	if err := repositorio.Abrir(t.Context(), "luis", terminal, 100_00, ahora); err != nil {
		t.Fatalf("Abrir() = %v", err)
	}
	cerrar := func(caja dominio.Caja) (dominio.Cierre, error) {
		return caja.Cerrar(map[dominio.Medio]int64{dominio.Efectivo: 90_00}, ahora.Add(8*time.Hour))
	}

	t.Run("si lo contado no sirve la caja sigue abierta", func(t *testing.T) {
		_, err := repositorio.Cerrar(t.Context(), "luis", func(dominio.Caja) (dominio.Cierre, error) { return dominio.Cierre{}, dominio.ErrMontoInvalido })
		if !errors.Is(err, dominio.ErrMontoInvalido) {
			t.Errorf("Cerrar() = %v, quiere %v", err, dominio.ErrMontoInvalido)
		}
		if _, err := repositorio.Abierta(t.Context(), "luis"); err != nil {
			t.Errorf("Abierta() = %v, quiere la caja", err)
		}
	})

	t.Run("guarda lo vendido y lo contado de cada medio", func(t *testing.T) {
		cierre, err := repositorio.Cerrar(t.Context(), "luis", cerrar)
		if err != nil || cierre.Diferencia() != -10_00 {
			t.Fatalf("Cerrar() = (%+v, %v), quiere que falten S/ 10", cierre, err)
		}
		contados := map[string]int64{}
		filas, err := pool.Query(t.Context(), "SELECT medio, contado_centimos FROM arqueos")
		if err != nil {
			t.Fatalf("leer los arqueos: %v", err)
		}
		defer filas.Close()
		for filas.Next() {
			var medio string
			var contado int64
			if err := filas.Scan(&medio, &contado); err != nil {
				t.Fatalf("leer un arqueo: %v", err)
			}
			contados[medio] = contado
		}
		if diff := cmp.Diff(map[string]int64{"efectivo": 90_00, "tarjeta": 0, "yape": 0}, contados); diff != "" {
			t.Errorf("arqueos (-quiere +obtenido):\n%s", diff)
		}
	})

	t.Run("una caja cerrada no se cierra otra vez y deja abrir la siguiente", func(t *testing.T) {
		if _, err := repositorio.Cerrar(t.Context(), "luis", cerrar); !errors.Is(err, dominio.ErrSinCaja) {
			t.Errorf("Cerrar() otra vez = %v, quiere %v", err, dominio.ErrSinCaja)
		}
		if err := repositorio.Abrir(t.Context(), "luis", terminal, 0, ahora.Add(24*time.Hour)); err != nil {
			t.Errorf("Abrir() al día siguiente = %v", err)
		}
	})
}
