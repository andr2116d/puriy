package valkey_test

import (
	"errors"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
	valkeygo "github.com/valkey-io/valkey-go"

	busqueda "github.com/andr2116d/puriy/backend/internal/busqueda/valkey"
	"github.com/andr2116d/puriy/backend/internal/reserva/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
	"github.com/andr2116d/puriy/backend/internal/reserva/valkey"
)

var _ aplicacion.Intentos = (*valkey.Intentos)(nil)

func nuevoValkey(t *testing.T) valkeygo.Client {
	t.Helper()
	if testing.Short() {
		t.Skip("requiere Docker")
	}
	contenedor, err := testcontainers.Run(t.Context(), "valkey/valkey:8.0",
		testcontainers.WithExposedPorts("6379/tcp"),
		testcontainers.WithCmd("valkey-server", "--requirepass", "puriy"),
		testcontainers.WithWaitStrategy(wait.ForListeningPort("6379/tcp")),
	)
	testcontainers.CleanupContainer(t, contenedor)
	if err != nil {
		t.Fatalf("levantar Valkey: %v", err)
	}
	direccion, err := contenedor.PortEndpoint(t.Context(), "6379/tcp", "")
	if err != nil {
		t.Fatalf("leer la dirección de Valkey: %v", err)
	}
	cliente, err := busqueda.Conectar(busqueda.Configuracion{Direccion: direccion, Contrasena: "puriy"})
	if err != nil {
		t.Fatalf("Conectar() = %v", err)
	}
	t.Cleanup(cliente.Close)
	return cliente
}

func TestIntentos(t *testing.T) {
	cliente := nuevoValkey(t)
	intentos := valkey.NuevosIntentos(func() valkeygo.Client { return cliente })
	bloqueada := func(t *testing.T, conexion string) bool {
		t.Helper()
		si, err := intentos.Bloqueada(t.Context(), conexion)
		if err != nil {
			t.Fatalf("Bloqueada(%s) = %v", conexion, err)
		}
		return si
	}
	fallar := func(t *testing.T, conexion string, veces int) {
		t.Helper()
		for range veces {
			if err := intentos.SumarFallo(t.Context(), conexion); err != nil {
				t.Fatalf("SumarFallo(%s) = %v", conexion, err)
			}
		}
	}
	quedan := func(t *testing.T, llave string) time.Duration {
		t.Helper()
		ms, err := cliente.Do(t.Context(), cliente.B().Pttl().Key(llave).Build()).AsInt64()
		if err != nil {
			t.Fatalf("PTTL(%s) = %v", llave, err)
		}
		return time.Duration(ms) * time.Millisecond
	}

	t.Run("una conexión nueva puede buscar", func(t *testing.T) {
		if bloqueada(t, "200.1.1.1") {
			t.Error("Bloqueada() = true, quiere false")
		}
	})

	t.Run("con un fallo menos que el máximo sigue buscando y la cuenta vence en una hora", func(t *testing.T) {
		fallar(t, "200.1.1.2", dominio.MaximoIntentosFallidos-1)

		if bloqueada(t, "200.1.1.2") {
			t.Error("Bloqueada() = true, quiere false")
		}
		if q := quedan(t, "reserva:fallos:200.1.1.2"); q <= 59*time.Minute || q > dominio.VentanaDeIntentos {
			t.Errorf("la cuenta vence en %v, quiere cerca de %v", q, dominio.VentanaDeIntentos)
		}
	})

	t.Run("al llegar al máximo queda bloqueada 15 minutos", func(t *testing.T) {
		fallar(t, "200.1.1.3", dominio.MaximoIntentosFallidos)

		if !bloqueada(t, "200.1.1.3") {
			t.Error("Bloqueada() = false, quiere true")
		}
		if q := quedan(t, "reserva:bloqueo:200.1.1.3"); q <= 14*time.Minute || q > dominio.BloqueoPorIntentos {
			t.Errorf("el bloqueo vence en %v, quiere cerca de %v", q, dominio.BloqueoPorIntentos)
		}
	})

	t.Run("el bloqueo de una conexión no toca a otra", func(t *testing.T) {
		fallar(t, "200.1.1.4", dominio.MaximoIntentosFallidos)

		if bloqueada(t, "200.1.1.5") {
			t.Error("Bloqueada() de otra conexión = true, quiere false")
		}
	})

	t.Run("sin Valkey no deja buscar", func(t *testing.T) {
		sinConexion := valkey.NuevosIntentos(func() valkeygo.Client { return nil })

		if _, err := sinConexion.Bloqueada(t.Context(), "200.1.1.1"); !errors.Is(err, valkey.ErrSinConexion) {
			t.Errorf("Bloqueada() = %v, quiere %v", err, valkey.ErrSinConexion)
		}
		if err := sinConexion.SumarFallo(t.Context(), "200.1.1.1"); !errors.Is(err, valkey.ErrSinConexion) {
			t.Errorf("SumarFallo() = %v, quiere %v", err, valkey.ErrSinConexion)
		}
	})
}
