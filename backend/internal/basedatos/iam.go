package basedatos

import (
	"context"
	"fmt"
	"net"
	"strconv"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/feature/rds/auth"
	"github.com/jackc/pgx/v5/pgxpool"
)

// NuevoFirmadorIAM firma los tokens con las credenciales del rol de la tarea. La firma se hace en
// la propia API, sin llamar a AWS, así que pedir un token por conexión no agrega demora.
func NuevoFirmadorIAM(config Configuracion, region string, credenciales aws.CredentialsProvider) Firmador {
	destino := net.JoinHostPort(config.Host, strconv.Itoa(config.Puerto))
	return func(ctx context.Context) (string, error) {
		token, err := auth.BuildAuthToken(ctx, destino, region, config.Usuario, credenciales)
		if err != nil {
			return "", fmt.Errorf("firmar el token de %s para %s: %w", destino, config.Usuario, err)
		}
		return token, nil
	}
}

// ConectarComoTarea entra con contraseña si la hay, como en local; si no, con un token de IAM
// firmado con las credenciales del rol de la tarea, como en AWS.
func ConectarComoTarea(ctx context.Context, config Configuracion) (*pgxpool.Pool, error) {
	var firmar Firmador
	if config.Contrasena == "" {
		aws, err := awsconfig.LoadDefaultConfig(ctx)
		if err != nil {
			return nil, fmt.Errorf("leer las credenciales de AWS: %w", err)
		}
		firmar = NuevoFirmadorIAM(config, aws.Region, aws.Credentials)
	}
	pool, err := Conectar(ctx, config, firmar)
	if err != nil {
		return nil, fmt.Errorf("conectar a la base: %w", err)
	}
	return pool, nil
}
