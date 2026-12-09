package basedatos_test

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"

	"github.com/andr2116d/puriy/backend/internal/basedatos"
)

// nuevoPostgres levanta un PostgreSQL 18, la misma versión de RDS, con la contraseña pedida.
func nuevoPostgres(t *testing.T, contrasena string) basedatos.Configuracion {
	t.Helper()
	if testing.Short() {
		t.Skip("requiere Docker")
	}
	ctx := t.Context()
	contenedor, err := tcpostgres.Run(ctx, "postgres:18",
		tcpostgres.WithDatabase("puriy"),
		tcpostgres.WithUsername("puriy"),
		tcpostgres.WithPassword(contrasena),
		tcpostgres.BasicWaitStrategies(),
	)
	testcontainers.CleanupContainer(t, contenedor)
	if err != nil {
		t.Fatalf("levantar PostgreSQL: %v", err)
	}
	host, err := contenedor.Host(ctx)
	if err != nil {
		t.Fatalf("leer el host de PostgreSQL: %v", err)
	}
	puerto, err := contenedor.MappedPort(ctx, "5432/tcp")
	if err != nil {
		t.Fatalf("leer el puerto de PostgreSQL: %v", err)
	}
	return basedatos.Configuracion{Host: host, Puerto: int(puerto.Num()), Nombre: "puriy", Usuario: "puriy"}
}

func TestConectar(t *testing.T) {
	t.Run("entra con la contraseña", func(t *testing.T) {
		config := nuevoPostgres(t, "secreta")
		config.Contrasena = "secreta"

		pool, err := basedatos.Conectar(t.Context(), config, nil)
		if err != nil {
			t.Fatalf("Conectar() = %v, quiere nil", err)
		}
		t.Cleanup(pool.Close)
	})

	t.Run("falla con una contraseña equivocada", func(t *testing.T) {
		config := nuevoPostgres(t, "secreta")
		config.Contrasena = "otra"

		if _, err := basedatos.Conectar(t.Context(), config, nil); err == nil {
			t.Error("Conectar() con contraseña equivocada = nil, quiere un error")
		}
	})

	t.Run("sin contraseña entra con un token nuevo en cada conexión", func(t *testing.T) {
		config := nuevoPostgres(t, "token-de-prueba")
		var pedidos atomic.Int32
		firmar := func(context.Context) (string, error) {
			pedidos.Add(1)
			return "token-de-prueba", nil
		}

		pool, err := basedatos.Conectar(t.Context(), config, firmar)
		if err != nil {
			t.Fatalf("Conectar() con token = %v, quiere nil", err)
		}
		t.Cleanup(pool.Close)
		conexion, err := pool.Acquire(t.Context())
		if err != nil {
			t.Fatalf("Acquire() = %v, quiere nil", err)
		}
		defer conexion.Release()
		otra, err := pool.Acquire(t.Context())
		if err != nil {
			t.Fatalf("Acquire() = %v, quiere nil", err)
		}
		defer otra.Release()

		if pedidos.Load() < 2 {
			t.Errorf("tokens pedidos para dos conexiones = %d, quiere al menos 2", pedidos.Load())
		}
	})

	t.Run("falla si no se puede firmar el token", func(t *testing.T) {
		config := nuevoPostgres(t, "token-de-prueba")
		errFirma := errors.New("sin credenciales")
		firmar := func(context.Context) (string, error) { return "", errFirma }

		if _, err := basedatos.Conectar(t.Context(), config, firmar); !errors.Is(err, errFirma) {
			t.Errorf("Conectar() = %v, quiere %v", err, errFirma)
		}
	})

	t.Run("sin contraseña ni firma no intenta conectarse", func(t *testing.T) {
		config := basedatos.Configuracion{Host: "localhost", Puerto: 5432, Nombre: "puriy", Usuario: "puriy_api"}

		if _, err := basedatos.Conectar(t.Context(), config, nil); !errors.Is(err, basedatos.ErrSinCredenciales) {
			t.Errorf("Conectar() = %v, quiere %v", err, basedatos.ErrSinCredenciales)
		}
	})
}

func TestConectarComoTarea(t *testing.T) {
	t.Run("con contraseña entra sin pedir credenciales de AWS", func(t *testing.T) {
		t.Setenv("AWS_CONFIG_FILE", "/no-existe")
		t.Setenv("AWS_SHARED_CREDENTIALS_FILE", "/no-existe")
		config := nuevoPostgres(t, "secreta")
		config.Contrasena = "secreta"

		pool, err := basedatos.ConectarComoTarea(t.Context(), config)
		if err != nil {
			t.Fatalf("ConectarComoTarea() = %v, quiere nil", err)
		}
		t.Cleanup(pool.Close)
	})

	t.Run("sin contraseña firma un token de IAM y la base lo rechaza si no es de RDS", func(t *testing.T) {
		t.Setenv("AWS_REGION", "sa-east-1")
		t.Setenv("AWS_ACCESS_KEY_ID", "AKIAPRUEBA")
		t.Setenv("AWS_SECRET_ACCESS_KEY", "secreta")
		config := nuevoPostgres(t, "secreta")

		if _, err := basedatos.ConectarComoTarea(t.Context(), config); err == nil {
			t.Error("ConectarComoTarea() sin contraseña contra un PostgreSQL común = nil, quiere el rechazo del token")
		}
	})
}

func TestLeerConfiguracion(t *testing.T) {
	variables := func(valores map[string]string) func(string) string {
		return func(nombre string) string { return valores[nombre] }
	}
	completas := map[string]string{
		"BASE_DATOS_HOST":    "puriy-project-dev.abc.sa-east-1.rds.amazonaws.com",
		"BASE_DATOS_PUERTO":  "5432",
		"BASE_DATOS_NOMBRE":  "puriy",
		"BASE_DATOS_USUARIO": "puriy_api",
		"BASE_DATOS_TLS":     "true",
	}
	con := func(cambios map[string]string) map[string]string {
		valores := map[string]string{}
		for nombre, valor := range completas {
			valores[nombre] = valor
		}
		for nombre, valor := range cambios {
			valores[nombre] = valor
		}
		return valores
	}

	t.Run("con todo lo de AWS", func(t *testing.T) {
		obtenida, err := basedatos.LeerConfiguracion(variables(completas))
		if err != nil {
			t.Fatalf("LeerConfiguracion() = %v, quiere nil", err)
		}
		quiere := basedatos.Configuracion{
			Host:    "puriy-project-dev.abc.sa-east-1.rds.amazonaws.com",
			Puerto:  5432,
			Nombre:  "puriy",
			Usuario: "puriy_api",
			TLS:     true,
		}
		if diff := cmp.Diff(quiere, obtenida); diff != "" {
			t.Errorf("LeerConfiguracion() (-quiere +obtenida):\n%s", diff)
		}
	})

	t.Run("en local con contraseña y sin TLS", func(t *testing.T) {
		obtenida, err := basedatos.LeerConfiguracion(variables(con(map[string]string{
			"BASE_DATOS_CONTRASENA": "puriy_api",
			"BASE_DATOS_TLS":        "false",
		})))
		if err != nil {
			t.Fatalf("LeerConfiguracion() = %v, quiere nil", err)
		}
		if obtenida.Contrasena != "puriy_api" || obtenida.TLS {
			t.Errorf("LeerConfiguracion() = contraseña %q y TLS %v, quiere \"puriy_api\" y false", obtenida.Contrasena, obtenida.TLS)
		}
	})

	pruebas := []struct {
		nombre  string
		cambios map[string]string
	}{
		{nombre: "sin host", cambios: map[string]string{"BASE_DATOS_HOST": ""}},
		{nombre: "sin nombre de la base", cambios: map[string]string{"BASE_DATOS_NOMBRE": ""}},
		{nombre: "sin usuario", cambios: map[string]string{"BASE_DATOS_USUARIO": ""}},
		{nombre: "puerto que no es un número", cambios: map[string]string{"BASE_DATOS_PUERTO": "cinco"}},
		{nombre: "puerto cero", cambios: map[string]string{"BASE_DATOS_PUERTO": "0"}},
		{nombre: "puerto fuera de rango", cambios: map[string]string{"BASE_DATOS_PUERTO": "65536"}},
		{nombre: "TLS que no es verdadero ni falso", cambios: map[string]string{"BASE_DATOS_TLS": "quizas"}},
		{nombre: "token de IAM sin TLS", cambios: map[string]string{"BASE_DATOS_TLS": "false"}},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			if _, err := basedatos.LeerConfiguracion(variables(con(p.cambios))); err == nil {
				t.Errorf("LeerConfiguracion() con %v = nil, quiere un error", p.cambios)
			}
		})
	}

	t.Run("el puerto por defecto es el de PostgreSQL", func(t *testing.T) {
		obtenida, err := basedatos.LeerConfiguracion(variables(con(map[string]string{"BASE_DATOS_PUERTO": ""})))
		if err != nil {
			t.Fatalf("LeerConfiguracion() = %v, quiere nil", err)
		}
		if obtenida.Puerto != 5432 {
			t.Errorf("Puerto = %d, quiere 5432", obtenida.Puerto)
		}
	})
}
