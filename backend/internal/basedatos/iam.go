package basedatos

import (
	"context"
	"fmt"
	"net"
	"strconv"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/rds/auth"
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
