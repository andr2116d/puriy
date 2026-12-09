package basedatos

import (
	"crypto/tls"
	"testing"
)

func TestConfiguracionDelPoolConTLS(t *testing.T) {
	config := Configuracion{Host: "puriy-project-dev.abc.sa-east-1.rds.amazonaws.com", Puerto: 5432, Nombre: "puriy", Usuario: "puriy_api", TLS: true}

	pool, err := configuracionDelPool(config, nil)
	if err != nil {
		t.Fatalf("configuracionDelPool() = %v, quiere nil", err)
	}

	cifrado := pool.ConnConfig.TLSConfig
	if cifrado == nil {
		t.Fatal("TLSConfig = nil, quiere TLS verificado contra RDS")
	}
	if cifrado.InsecureSkipVerify || cifrado.ServerName != config.Host {
		t.Errorf("TLS verifica %q con InsecureSkipVerify %v, quiere verificar %q", cifrado.ServerName, cifrado.InsecureSkipVerify, config.Host)
	}
	if cifrado.MinVersion < tls.VersionTLS12 {
		t.Errorf("MinVersion = %x, quiere al menos TLS 1.2", cifrado.MinVersion)
	}
	if cifrado.RootCAs == nil || cifrado.RootCAs.Equal(nil) {
		t.Error("RootCAs vacío, quiere los certificados de RDS")
	}
	if len(pool.ConnConfig.Fallbacks) != 0 {
		t.Errorf("Fallbacks = %d, quiere 0: sin TLS no debe intentar conectarse", len(pool.ConnConfig.Fallbacks))
	}
}

func TestConfiguracionDelPoolSinTLS(t *testing.T) {
	config := Configuracion{Host: "postgres", Puerto: 5432, Nombre: "puriy", Usuario: "puriy_api", Contrasena: "puriy_api"}

	pool, err := configuracionDelPool(config, nil)
	if err != nil {
		t.Fatalf("configuracionDelPool() = %v, quiere nil", err)
	}
	if pool.ConnConfig.TLSConfig != nil {
		t.Error("TLSConfig distinto de nil, quiere sin TLS para el PostgreSQL local")
	}
}
