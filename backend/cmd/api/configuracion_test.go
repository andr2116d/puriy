package main

import (
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/andr2116d/puriy/backend/internal/acceso/cognito"
	"github.com/andr2116d/puriy/backend/internal/basedatos"
	"github.com/andr2116d/puriy/backend/internal/busqueda/valkey"
)

func variables(valores map[string]string) func(string) string {
	return func(nombre string) string { return valores[nombre] }
}

func completas() map[string]string {
	return map[string]string{
		"COGNITO_EMISOR_PASAJEROS":  "https://cognito-idp.sa-east-1.amazonaws.com/sa-east-1_Pasajeros",
		"COGNITO_CLIENTE_PASAJEROS": "cliente-pasajeros",
		"COGNITO_EMISOR_PERSONAL":   "https://cognito-idp.sa-east-1.amazonaws.com/sa-east-1_Personal",
		"COGNITO_CLIENTE_PERSONAL":  "cliente-personal",
		"BASE_DATOS_HOST":           "puriy-project-dev.abc.sa-east-1.rds.amazonaws.com",
		"BASE_DATOS_NOMBRE":         "puriy",
		"BASE_DATOS_USUARIO":        "puriy_api",
		"BASE_DATOS_TLS":            "true",
		"BUCKET_MEDIOS":             "puriy-project-dev-medios",
		"BUCKET_DOCUMENTOS":         "puriy-project-dev-documentos-123456789012",
		"ORIGEN_FOTOS":              "https://d123.cloudfront.net",
		"ORIGEN_WEB":                "https://dev.puriy.pe/",
		"LLAVE_DATOS_PERSONALES":    "alias/puriy-project-dev-datos-personales",
		"LLAVE_HUELLA_DOCUMENTOS":   "alias/puriy-project-dev-datos-personales-huella",
		"LLAVE_FIRMA_BOLETOS":       "alias/puriy-project-dev-documentos-firma",
		"COGNITO_GRUPO_PASAJEROS":   "sa-east-1_Pasajeros",
		"CORREO_REMITENTE":          "no-reply@dev.puriy.pe",
	}
}

func TestLeerConfiguracion(t *testing.T) {
	obtenida, err := leerConfiguracion(variables(completas()))
	if err != nil {
		t.Fatalf("leerConfiguracion() error = %v", err)
	}

	quiere := configuracion{
		puerto: "8080",
		emisores: []cognito.Emisor{
			{
				URL:       "https://cognito-idp.sa-east-1.amazonaws.com/sa-east-1_Pasajeros",
				URLLlaves: "https://cognito-idp.sa-east-1.amazonaws.com/sa-east-1_Pasajeros/.well-known/jwks.json",
				ClienteID: "cliente-pasajeros",
			},
			{
				URL:       "https://cognito-idp.sa-east-1.amazonaws.com/sa-east-1_Personal",
				URLLlaves: "https://cognito-idp.sa-east-1.amazonaws.com/sa-east-1_Personal/.well-known/jwks.json",
				ClienteID: "cliente-personal",
				Personal:  true,
			},
		},
		base: basedatos.Configuracion{
			Host:    "puriy-project-dev.abc.sa-east-1.rds.amazonaws.com",
			Puerto:  5432,
			Nombre:  "puriy",
			Usuario: "puriy_api",
			TLS:     true,
		},
		bucketMedios:     "puriy-project-dev-medios",
		bucketDocumentos: "puriy-project-dev-documentos-123456789012",
		origenFotos:      "https://d123.cloudfront.net",
		origenWeb:        "https://dev.puriy.pe",
		llaveDatos:       "alias/puriy-project-dev-datos-personales",
		llaveHuella:      "alias/puriy-project-dev-datos-personales-huella",
		llaveFirma:       "alias/puriy-project-dev-documentos-firma",
		cuentas: configuracionCuentas{
			grupoPasajeros:   "sa-east-1_Pasajeros",
			clientePasajeros: "cliente-pasajeros",
			remitente:        "no-reply@dev.puriy.pe",
		},
	}
	if diff := cmp.Diff(quiere, obtenida, cmp.AllowUnexported(configuracion{}, configuracionCuentas{})); diff != "" {
		t.Errorf("leerConfiguracion() (-quiere +obtenida):\n%s", diff)
	}
}

func TestLeerConfiguracionDelCorreo(t *testing.T) {
	t.Run("con el configuration set del entorno, los correos salen por él", func(t *testing.T) {
		valores := completas()
		valores["CORREO_CONFIGURACION"] = "puriy-project-dev-correo"

		obtenida, err := leerConfiguracion(variables(valores))

		if err != nil || obtenida.cuentas.configuracion != "puriy-project-dev-correo" {
			t.Errorf("leerConfiguracion() = %q, %v, quiere puriy-project-dev-correo", obtenida.cuentas.configuracion, err)
		}
	})

	t.Run("sin configuration set, como en local, igual arranca", func(t *testing.T) {
		obtenida, err := leerConfiguracion(variables(completas()))

		if err != nil || obtenida.cuentas.configuracion != "" {
			t.Errorf("leerConfiguracion() = %q, %v, quiere vacío", obtenida.cuentas.configuracion, err)
		}
	})
}

func TestLeerConfiguracionConPuerto(t *testing.T) {
	valores := completas()
	valores["PUERTO"] = "9090"

	obtenida, err := leerConfiguracion(variables(valores))

	if err != nil || obtenida.puerto != "9090" {
		t.Errorf("leerConfiguracion() puerto = %q, %v, quiere 9090, nil", obtenida.puerto, err)
	}
}

func TestLeerConfiguracionIncompleta(t *testing.T) {
	for nombre := range completas() {
		t.Run("sin "+nombre, func(t *testing.T) {
			valores := completas()
			delete(valores, nombre)

			_, err := leerConfiguracion(variables(valores))

			if err == nil || !strings.Contains(err.Error(), nombre) {
				t.Errorf("leerConfiguracion() error = %v, quiere uno que nombre %s", err, nombre)
			}
		})
	}
}

func TestLeerConfiguracionProxiesConfiables(t *testing.T) {
	pruebas := []struct {
		valor  string
		quiere int
	}{
		{valor: "", quiere: 0},
		{valor: "0", quiere: 0},
		{valor: "2", quiere: 2},
	}
	for _, p := range pruebas {
		t.Run("con "+p.valor, func(t *testing.T) {
			valores := completas()
			valores["PROXIES_CONFIABLES"] = p.valor

			obtenida, err := leerConfiguracion(variables(valores))

			if err != nil || obtenida.proxiesConfiables != p.quiere {
				t.Errorf("leerConfiguracion() proxies = %d, %v; quiere %d", obtenida.proxiesConfiables, err, p.quiere)
			}
		})
	}

	for _, valor := range []string{"-1", "dos"} {
		t.Run("rechaza "+valor, func(t *testing.T) {
			valores := completas()
			valores["PROXIES_CONFIABLES"] = valor

			if _, err := leerConfiguracion(variables(valores)); err == nil || !strings.Contains(err.Error(), "PROXIES_CONFIABLES") {
				t.Errorf("leerConfiguracion() = %v, quiere un error que nombre PROXIES_CONFIABLES", err)
			}
		})
	}
}

func TestLeerConfiguracionDatosDeEjemplo(t *testing.T) {
	pruebas := []struct {
		nombre string
		valor  string
		quiere bool
	}{
		{nombre: "sin la variable, como en prod, están apagados", valor: "", quiere: false},
		{nombre: "con true, como en dev y qa, están prendidos", valor: "true", quiere: true},
		{nombre: "con false están apagados", valor: "false", quiere: false},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			valores := completas()
			valores["DATOS_DE_EJEMPLO"] = p.valor

			obtenida, err := leerConfiguracion(variables(valores))

			if err != nil || obtenida.datosDeEjemplo != p.quiere {
				t.Errorf("leerConfiguracion(DATOS_DE_EJEMPLO=%q) = %v, %v, quiere %v, nil", p.valor, obtenida.datosDeEjemplo, err, p.quiere)
			}
		})
	}

	t.Run("un valor que no es true ni false es un error", func(t *testing.T) {
		valores := completas()
		valores["DATOS_DE_EJEMPLO"] = "quizas"

		if _, err := leerConfiguracion(variables(valores)); err == nil {
			t.Error("leerConfiguracion(DATOS_DE_EJEMPLO=quizas) = nil, quiere un error")
		}
	})
}

func TestLeerConfiguracionCache(t *testing.T) {
	t.Run("sin dirección se busca directo en la base", func(t *testing.T) {
		obtenida, err := leerConfiguracion(variables(completas()))
		if err != nil || obtenida.cache != nil {
			t.Errorf("leerConfiguracion() = %v, %v, quiere sin caché", obtenida.cache, err)
		}
	})

	pruebas := []struct {
		nombre string
		tls    string
		quiere valkey.Configuracion
	}{
		{nombre: "con TLS si no se dice nada", quiere: valkey.Configuracion{Direccion: "cache.puriy:6379", Contrasena: "secreta", TLS: true}},
		{nombre: "sin TLS en local", tls: "false", quiere: valkey.Configuracion{Direccion: "cache.puriy:6379", Contrasena: "secreta"}},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			valores := completas()
			valores["CACHE_DIRECCION"] = "cache.puriy:6379"
			valores["CACHE_CONTRASENA"] = "secreta"
			valores["CACHE_TLS"] = p.tls
			obtenida, err := leerConfiguracion(variables(valores))
			if err != nil {
				t.Fatalf("leerConfiguracion() error = %v", err)
			}
			if diff := cmp.Diff(&p.quiere, obtenida.cache); diff != "" {
				t.Errorf("leerConfiguracion().cache (-quiere +obtenido):\n%s", diff)
			}
		})
	}

	t.Run("una dirección sin contraseña es un error", func(t *testing.T) {
		valores := completas()
		valores["CACHE_DIRECCION"] = "cache.puriy:6379"
		if _, err := leerConfiguracion(variables(valores)); err == nil || !strings.Contains(err.Error(), "CACHE_CONTRASENA") {
			t.Errorf("leerConfiguracion() = %v, quiere un error que nombre CACHE_CONTRASENA", err)
		}
	})

	t.Run("un TLS que no es true ni false es un error", func(t *testing.T) {
		valores := completas()
		valores["CACHE_DIRECCION"] = "cache.puriy:6379"
		valores["CACHE_CONTRASENA"] = "secreta"
		valores["CACHE_TLS"] = "quizas"
		if _, err := leerConfiguracion(variables(valores)); err == nil {
			t.Error("leerConfiguracion(CACHE_TLS=quizas) = nil, quiere un error")
		}
	})
}

func TestLeerConfiguracionConUnOrigenQueNoEsUnEnlace(t *testing.T) {
	for _, nombre := range []string{"ORIGEN_FOTOS", "ORIGEN_WEB"} {
		for _, origen := range []string{"", "d123.cloudfront.net", "ftp://fotos.puriy", "https://"} {
			t.Run(nombre+"="+origen, func(t *testing.T) {
				valores := completas()
				valores[nombre] = origen
				if _, err := leerConfiguracion(variables(valores)); err == nil || !strings.Contains(err.Error(), nombre) {
					t.Errorf("leerConfiguracion() = %v, quiere un error que nombre %s", err, nombre)
				}
			})
		}
	}
}
