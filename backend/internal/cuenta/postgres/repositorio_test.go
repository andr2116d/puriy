package postgres_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/andr2116d/puriy/backend/internal/basedatos/basedatosprueba"
	"github.com/andr2116d/puriy/backend/internal/cuenta/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/cuenta/dominio"
	"github.com/andr2116d/puriy/backend/internal/cuenta/postgres"
)

type descifradorDePrueba struct{}

func (descifradorDePrueba) Descifrar(_ context.Context, cifrado []byte) ([]byte, error) {
	return cifrado, nil
}

const (
	ana  = "6f1c1b4e-0000-4000-8000-000000000001"
	otra = "6f1c1b4e-0000-4000-8000-000000000002"
)

func pendiente(usuario, huella string) aplicacion.Pendiente {
	return aplicacion.Pendiente{
		Usuario:     usuario,
		Huella:      []byte(huella),
		Datos:       []byte(`{"correo":"ana@correo.pe","tipoDocumento":"DNI","numeroDocumento":"45678912"}`),
		Terminos:    dominio.VersionTerminos,
		AceptadosEn: time.Date(2026, 12, 11, 15, 0, 0, 0, time.UTC),
	}
}

func contar(t *testing.T, pool *pgxpool.Pool, sql string) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(t.Context(), sql).Scan(&n); err != nil {
		t.Fatalf("QueryRow(%q) = %v", sql, err)
	}
	return n
}

func TestGuardarRegistro(t *testing.T) {
	if testing.Short() {
		t.Skip("requiere Docker")
	}
	pool := basedatosprueba.Migrada(t).API
	repositorio := postgres.NuevoRepositorio(pool)

	t.Run("guarda el registro y lo reemplaza si se repite", func(t *testing.T) {
		if err := repositorio.GuardarRegistro(t.Context(), pendiente(ana, "huella-1")); err != nil {
			t.Fatalf("GuardarRegistro() = %v, quiere nil", err)
		}
		if err := repositorio.GuardarRegistro(t.Context(), pendiente(ana, "huella-2")); err != nil {
			t.Fatalf("GuardarRegistro() repetido = %v, quiere nil", err)
		}
		if n := contar(t, pool, "SELECT count(*) FROM registros WHERE huella = 'huella-2'::bytea"); n != 1 {
			t.Errorf("registros con la huella nueva = %d, quiere 1", n)
		}
	})

	t.Run("borra el registro de una cuenta que se vuelve a crear", func(t *testing.T) {
		if err := repositorio.BorrarRegistro(t.Context(), ana); err != nil {
			t.Fatalf("BorrarRegistro() = %v", err)
		}
		if n := contar(t, pool, "SELECT count(*) FROM registros"); n != 0 {
			t.Errorf("registros = %d, quiere 0", n)
		}
		if err := repositorio.BorrarRegistro(t.Context(), ana); err != nil {
			t.Errorf("BorrarRegistro() de nuevo = %v, quiere nil", err)
		}
	})
}

func TestConfirmarPerfil(t *testing.T) {
	if testing.Short() {
		t.Skip("requiere Docker")
	}
	pool := basedatosprueba.Migrada(t).API
	repositorio := postgres.NuevoRepositorio(pool)
	confirmacion := aplicacion.NuevaConfirmacion(repositorio, descifradorDePrueba{})
	if err := repositorio.GuardarRegistro(t.Context(), pendiente(ana, "huella-ana")); err != nil {
		t.Fatalf("GuardarRegistro() = %v", err)
	}

	t.Run("dos disparadores a la vez dejan un perfil y un solo aviso", func(t *testing.T) {
		var espera sync.WaitGroup
		errores := make([]error, 2)
		for i := range errores {
			espera.Go(func() { errores[i] = confirmacion.Confirmar(t.Context(), ana) })
		}
		espera.Wait()

		if err := errors.Join(errores...); err != nil {
			t.Fatalf("Confirmar() = %v, quiere nil", err)
		}
		if n := contar(t, pool, "SELECT count(*) FROM perfiles"); n != 1 {
			t.Errorf("perfiles = %d, quiere 1", n)
		}
		if n := contar(t, pool, "SELECT count(*) FROM eventos WHERE tema = 'cuentas' AND tipo = 'CuentaConfirmada'"); n != 1 {
			t.Errorf("eventos CuentaConfirmada = %d, quiere 1", n)
		}
		if n := contar(t, pool, "SELECT count(*) FROM registros"); n != 0 {
			t.Errorf("registros pendientes = %d, quiere 0", n)
		}
	})

	t.Run("el documento ya tiene cuenta", func(t *testing.T) {
		tomado, err := repositorio.DocumentoConCuenta(t.Context(), []byte("huella-ana"))
		if err != nil || !tomado {
			t.Errorf("DocumentoConCuenta() = (%v, %v), quiere (true, nil)", tomado, err)
		}
		libre, err := repositorio.DocumentoConCuenta(t.Context(), []byte("huella-otra"))
		if err != nil || libre {
			t.Errorf("DocumentoConCuenta() de otro = (%v, %v), quiere (false, nil)", libre, err)
		}
	})

	t.Run("otra cuenta con el mismo documento no se confirma", func(t *testing.T) {
		if err := repositorio.GuardarRegistro(t.Context(), pendiente(otra, "huella-ana")); err != nil {
			t.Fatalf("GuardarRegistro() = %v", err)
		}

		if err := confirmacion.Confirmar(t.Context(), otra); !errors.Is(err, dominio.ErrDocumentoRegistrado) {
			t.Errorf("Confirmar() = %v, quiere ErrDocumentoRegistrado", err)
		}
		if n := contar(t, pool, "SELECT count(*) FROM registros"); n != 1 {
			t.Errorf("registros pendientes = %d, quiere 1: el de la otra cuenta sigue ahí", n)
		}
	})
}
