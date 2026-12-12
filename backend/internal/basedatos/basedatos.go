// Package basedatos abre el pool de conexiones a PostgreSQL. En AWS la API entra con un token de
// IAM por TLS verificado contra RDS; en local entra con contraseña.
package basedatos

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	_ "embed"
	"errors"
	"fmt"
	"strconv"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const puertoPorDefecto = 5432

// ErrSinCredenciales indica que no hay contraseña ni forma de firmar un token de IAM.
var ErrSinCredenciales = errors.New("sin contraseña ni firma de token para la base de datos")

// Los certificados raíz de RDS de todas las regiones, tal como los publica AWS.
//
//go:embed rds-global.pem
var certificadosRDS []byte

// Configuracion dice a qué base entrar y cómo. Con Contrasena vacía se entra con un token de IAM.
type Configuracion struct {
	Host       string
	Puerto     int
	Nombre     string
	Usuario    string
	Contrasena string
	TLS        bool
}

// Firmador devuelve un token de IAM nuevo para entrar a la base. Un token vence a los 15 minutos,
// por eso se pide uno en cada conexión.
type Firmador func(ctx context.Context) (string, error)

// LeerConfiguracion lee la base de las variables BASE_DATOS_*. El token de IAM exige TLS, porque
// RDS lo rechaza por una conexión sin cifrar.
func LeerConfiguracion(variable func(string) string) (Configuracion, error) {
	config := Configuracion{
		Host:       variable("BASE_DATOS_HOST"),
		Puerto:     puertoPorDefecto,
		Nombre:     variable("BASE_DATOS_NOMBRE"),
		Usuario:    variable("BASE_DATOS_USUARIO"),
		Contrasena: variable("BASE_DATOS_CONTRASENA"),
	}
	for nombre, valor := range map[string]string{"BASE_DATOS_HOST": config.Host, "BASE_DATOS_NOMBRE": config.Nombre, "BASE_DATOS_USUARIO": config.Usuario} {
		if valor == "" {
			return Configuracion{}, fmt.Errorf("falta la variable de entorno %s", nombre)
		}
	}
	if texto := variable("BASE_DATOS_PUERTO"); texto != "" {
		puerto, err := strconv.Atoi(texto)
		if err != nil || puerto < 1 || puerto > 65535 {
			return Configuracion{}, fmt.Errorf("BASE_DATOS_PUERTO %q no es un puerto válido", texto)
		}
		config.Puerto = puerto
	}
	tlsHabilitado, err := strconv.ParseBool(variable("BASE_DATOS_TLS"))
	if err != nil {
		return Configuracion{}, fmt.Errorf("BASE_DATOS_TLS debe ser true o false: %w", err)
	}
	config.TLS = tlsHabilitado
	if config.Contrasena == "" && !config.TLS {
		return Configuracion{}, errors.New("el token de IAM necesita BASE_DATOS_TLS en true")
	}
	return config, nil
}

// Conectar abre el pool y revisa que la base responda, así un error de red, de permisos o de
// certificado se ve al arrancar y no en el primer pedido.
func Conectar(ctx context.Context, config Configuracion, firmar Firmador) (*pgxpool.Pool, error) {
	if config.Contrasena == "" && firmar == nil {
		return nil, ErrSinCredenciales
	}
	opciones, err := configuracionDelPool(config, firmar)
	if err != nil {
		return nil, err
	}
	pool, err := pgxpool.NewWithConfig(ctx, opciones)
	if err != nil {
		return nil, fmt.Errorf("crear el pool de %s: %w", config.Host, err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("conectar a %s como %s: %w", config.Host, config.Usuario, err)
	}
	return pool, nil
}

func configuracionDelPool(config Configuracion, firmar Firmador) (*pgxpool.Config, error) {
	modo := "disable"
	if config.TLS {
		modo = "verify-full"
	}
	opciones, err := pgxpool.ParseConfig(fmt.Sprintf("host=%s port=%d dbname=%s user=%s sslmode=%s", config.Host, config.Puerto, config.Nombre, config.Usuario, modo))
	if err != nil {
		return nil, fmt.Errorf("armar la configuración de la base: %w", err)
	}
	opciones.ConnConfig.Password = config.Contrasena
	if config.TLS {
		// La base presenta un certificado de RDS; RDS Proxy, uno de ACM firmado por las raíces de
		// Amazon que trae el sistema. Se aceptan los dos.
		raices, err := x509.SystemCertPool()
		if err != nil {
			raices = x509.NewCertPool()
		}
		if !raices.AppendCertsFromPEM(certificadosRDS) {
			return nil, errors.New("leer los certificados de RDS")
		}
		opciones.ConnConfig.TLSConfig = &tls.Config{ServerName: config.Host, RootCAs: raices, MinVersion: tls.VersionTLS12}
		opciones.ConnConfig.Fallbacks = nil
	}
	if config.Contrasena == "" && firmar != nil {
		opciones.BeforeConnect = func(ctx context.Context, conexion *pgx.ConnConfig) error {
			token, err := firmar(ctx)
			if err != nil {
				return fmt.Errorf("firmar el token de la base: %w", err)
			}
			conexion.Password = token
			return nil
		}
	}
	return opciones, nil
}
