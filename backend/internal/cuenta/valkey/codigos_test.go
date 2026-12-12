package valkey_test

import (
	"bytes"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
	valkeygo "github.com/valkey-io/valkey-go"

	busqueda "github.com/andr2116d/puriy/backend/internal/busqueda/valkey"
	"github.com/andr2116d/puriy/backend/internal/cuenta/valkey"
)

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

func milisegundosQueQuedan(t *testing.T, cliente valkeygo.Client, llave string) int64 {
	t.Helper()
	quedan, err := cliente.Do(t.Context(), cliente.B().Pttl().Key(llave).Build()).AsInt64()
	if err != nil {
		t.Fatalf("PTTL(%s) = %v", llave, err)
	}
	return quedan
}

func TestCodigos(t *testing.T) {
	cliente := nuevoValkey(t)
	codigos := valkey.NuevosCodigos(func() valkeygo.Client { return cliente })

	t.Run("guarda la huella con su vigencia y sin intentos", func(t *testing.T) {
		if err := codigos.Guardar(t.Context(), "ana@correo.pe", []byte{0, 1, 2}, 15*time.Minute); err != nil {
			t.Fatalf("Guardar() = %v", err)
		}
		guardado, existe, err := codigos.Leer(t.Context(), "ana@correo.pe")
		if err != nil || !existe || !bytes.Equal(guardado.Huella, []byte{0, 1, 2}) || guardado.Intentos != 0 {
			t.Errorf("Leer() = (%+v, %v, %v), quiere la huella sin intentos", guardado, existe, err)
		}
		if quedan := milisegundosQueQuedan(t, cliente, "cuenta:codigo:ana@correo.pe"); quedan <= 14*60*1000 || quedan > 15*60*1000 {
			t.Errorf("vigencia = %d ms, quiere 15 minutos", quedan)
		}
	})

	t.Run("suma intentos y un código nuevo los pone en cero", func(t *testing.T) {
		for range 2 {
			if err := codigos.SumarIntento(t.Context(), "ana@correo.pe"); err != nil {
				t.Fatalf("SumarIntento() = %v", err)
			}
		}
		if guardado, _, _ := codigos.Leer(t.Context(), "ana@correo.pe"); guardado.Intentos != 2 {
			t.Errorf("Intentos = %d, quiere 2", guardado.Intentos)
		}
		if err := codigos.Guardar(t.Context(), "ana@correo.pe", []byte{9}, time.Minute); err != nil {
			t.Fatalf("Guardar() = %v", err)
		}
		if guardado, _, _ := codigos.Leer(t.Context(), "ana@correo.pe"); guardado.Intentos != 0 {
			t.Errorf("Intentos = %d, quiere 0 con el código nuevo", guardado.Intentos)
		}
	})

	t.Run("sumar un intento a un código vencido no lo revive sin vigencia", func(t *testing.T) {
		if err := codigos.SumarIntento(t.Context(), "nadie@correo.pe"); err != nil {
			t.Fatalf("SumarIntento() = %v", err)
		}
		if _, existe, _ := codigos.Leer(t.Context(), "nadie@correo.pe"); existe {
			t.Error("un intento no debe crear un código que no existe")
		}
	})

	t.Run("borrar lo deja sin código", func(t *testing.T) {
		if err := codigos.Borrar(t.Context(), "ana@correo.pe"); err != nil {
			t.Fatalf("Borrar() = %v", err)
		}
		if _, existe, err := codigos.Leer(t.Context(), "ana@correo.pe"); existe || err != nil {
			t.Errorf("Leer() = (%v, %v), quiere (false, nil)", existe, err)
		}
	})

	t.Run("cuenta los intentos de una conexión en una ventana que empieza con el primero", func(t *testing.T) {
		for quiere := 1; quiere <= 3; quiere++ {
			n, err := codigos.ContarIntento(t.Context(), "registros:200.1.1.1", time.Hour)
			if err != nil || n != quiere {
				t.Errorf("ContarIntento() = (%d, %v), quiere (%d, nil)", n, err, quiere)
			}
		}
		if quedan := milisegundosQueQuedan(t, cliente, "cuenta:registros:200.1.1.1"); quedan <= 59*60*1000 {
			t.Errorf("ventana = %d ms, quiere una hora desde el primer intento", quedan)
		}
	})

	t.Run("sin conexión a Valkey falla en lugar de dejar pasar", func(t *testing.T) {
		sinConexion := valkey.NuevosCodigos(func() valkeygo.Client { return nil })
		if _, err := sinConexion.ContarIntento(t.Context(), "registros:200.1.1.1", time.Hour); err == nil {
			t.Error("ContarIntento() = nil, quiere un error")
		}
	})
}
