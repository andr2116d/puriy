package basedatos_test

import (
	"net/url"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/credentials"

	"github.com/andr2116d/puriy/backend/internal/basedatos"
)

func TestFirmadorIAM(t *testing.T) {
	config := basedatos.Configuracion{Host: "puriy-project-dev.abc.sa-east-1.rds.amazonaws.com", Puerto: 5432, Nombre: "puriy", Usuario: "puriy_api", TLS: true}
	credenciales := credentials.NewStaticCredentialsProvider("AKIAPRUEBA", "secreto-de-prueba", "")

	token, err := basedatos.NuevoFirmadorIAM(config, "sa-east-1", credenciales)(t.Context())
	if err != nil {
		t.Fatalf("firmar() = %v, quiere nil", err)
	}

	pedido, err := url.Parse("https://" + token)
	if err != nil {
		t.Fatalf("el token %q no es un pedido firmado: %v", token, err)
	}
	if pedido.Host != "puriy-project-dev.abc.sa-east-1.rds.amazonaws.com:5432" {
		t.Errorf("host del token = %q, quiere el de la base con su puerto", pedido.Host)
	}
	valores := pedido.Query()
	if valores.Get("Action") != "connect" || valores.Get("DBUser") != "puriy_api" {
		t.Errorf("token para Action %q y DBUser %q, quiere connect y puriy_api", valores.Get("Action"), valores.Get("DBUser"))
	}
	if !strings.Contains(valores.Get("X-Amz-Credential"), "/sa-east-1/rds-db/") {
		t.Errorf("credencial del token = %q, quiere firmada para rds-db en sa-east-1", valores.Get("X-Amz-Credential"))
	}
}
