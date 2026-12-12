package main

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/andr2116d/puriy/backend/internal/acceso/cognito"
	"github.com/andr2116d/puriy/backend/internal/basedatos"
	"github.com/andr2116d/puriy/backend/internal/busqueda/valkey"
)

const puertoPorDefecto = "8080"

type configuracion struct {
	puerto   string
	emisores []cognito.Emisor
	base     basedatos.Configuracion
	// bucketMedios es donde se suben las fotos de los buses con un enlace firmado.
	bucketMedios string
	// bucketDocumentos guarda los boletos y los comprobantes, que se bajan con un enlace firmado.
	bucketDocumentos string
	// origenFotos es desde donde la web pide las fotos: la distribución de CloudFront de medios en
	// AWS y el S3 de LocalStack en local. Las fotos nunca pasan por la API.
	origenFotos string
	// origenWeb es donde se abre la web, para armar el enlace de pago que llega por correo.
	origenWeb string
	// llaveDatos cifra los datos de los pasajeros y llaveHuella calcula la huella de sus documentos.
	llaveDatos  string
	llaveHuella string
	// llaveFirma verifica el QR de cada boleto al embarcar.
	llaveFirma string
	// datosDeEjemplo deja cargar las 50 rutas de ejemplo. Solo se prende en dev, qa y local.
	datosDeEjemplo bool
	// cache es el Valkey donde se guardan las búsquedas unos segundos. Sin él, se busca directo en
	// la base, como en local mientras ninguna medición lo pida.
	cache   *valkey.Configuracion
	cuentas configuracionCuentas
	// proxiesConfiables son los saltos que agregan una IP al final de X-Forwarded-For: CloudFront
	// y el balanceador en AWS, ninguno en local. Con ellos se cuentan los intentos de cada conexión.
	proxiesConfiables int
}

// configuracionCuentas es lo que necesita la creación de cuentas de los pasajeros.
type configuracionCuentas struct {
	grupoPasajeros   string
	clientePasajeros string
	// remitente es la única dirección desde la que el rol de la API puede mandar correos.
	remitente string
	// configuracion es el configuration set de SES que avisa los rebotes; en local no hay.
	configuracion string
}

func leerConfiguracion(variable func(string) string) (configuracion, error) {
	c := configuracion{puerto: variable("PUERTO")}
	if c.puerto == "" {
		c.puerto = puertoPorDefecto
	}

	grupos := []struct {
		sufijo   string
		personal bool
	}{
		{sufijo: "PASAJEROS"},
		{sufijo: "PERSONAL", personal: true},
	}
	for _, g := range grupos {
		emisor, err := requerida(variable, "COGNITO_EMISOR_"+g.sufijo)
		if err != nil {
			return configuracion{}, err
		}
		cliente, err := requerida(variable, "COGNITO_CLIENTE_"+g.sufijo)
		if err != nil {
			return configuracion{}, err
		}
		emisor = strings.TrimSuffix(emisor, "/")
		c.emisores = append(c.emisores, cognito.Emisor{
			URL:       emisor,
			URLLlaves: emisor + "/.well-known/jwks.json",
			ClienteID: cliente,
			Personal:  g.personal,
		})
	}
	base, err := basedatos.LeerConfiguracion(variable)
	if err != nil {
		return configuracion{}, err
	}
	c.base = base
	c.bucketMedios, err = requerida(variable, "BUCKET_MEDIOS")
	if err != nil {
		return configuracion{}, err
	}
	if c.bucketDocumentos, err = requerida(variable, "BUCKET_DOCUMENTOS"); err != nil {
		return configuracion{}, err
	}
	c.origenFotos, err = leerOrigen(variable, "ORIGEN_FOTOS")
	if err != nil {
		return configuracion{}, err
	}
	if c.origenWeb, err = leerOrigen(variable, "ORIGEN_WEB"); err != nil {
		return configuracion{}, err
	}
	if c.llaveDatos, err = requerida(variable, "LLAVE_DATOS_PERSONALES"); err != nil {
		return configuracion{}, err
	}
	if c.llaveHuella, err = requerida(variable, "LLAVE_HUELLA_DOCUMENTOS"); err != nil {
		return configuracion{}, err
	}
	if c.llaveFirma, err = requerida(variable, "LLAVE_FIRMA_BOLETOS"); err != nil {
		return configuracion{}, err
	}
	if texto := variable("DATOS_DE_EJEMPLO"); texto != "" {
		c.datosDeEjemplo, err = strconv.ParseBool(texto)
		if err != nil {
			return configuracion{}, fmt.Errorf("DATOS_DE_EJEMPLO debe ser true o false: %w", err)
		}
	}
	c.cache, err = leerCache(variable)
	if err != nil {
		return configuracion{}, err
	}
	c.cuentas, err = leerCuentas(variable)
	if err != nil {
		return configuracion{}, err
	}
	if texto := variable("PROXIES_CONFIABLES"); texto != "" {
		c.proxiesConfiables, err = strconv.Atoi(texto)
		if err != nil || c.proxiesConfiables < 0 {
			return configuracion{}, fmt.Errorf("PROXIES_CONFIABLES debe ser un número de 0 en adelante: %q", texto)
		}
	}
	return c, nil
}

func leerCuentas(variable func(string) string) (configuracionCuentas, error) {
	cuentas := configuracionCuentas{clientePasajeros: variable("COGNITO_CLIENTE_PASAJEROS")}
	var err error
	if cuentas.grupoPasajeros, err = requerida(variable, "COGNITO_GRUPO_PASAJEROS"); err != nil {
		return configuracionCuentas{}, err
	}
	if cuentas.remitente, err = requerida(variable, "CORREO_REMITENTE"); err != nil {
		return configuracionCuentas{}, err
	}
	cuentas.configuracion = variable("CORREO_CONFIGURACION")
	return cuentas, nil
}

func leerOrigen(variable func(string) string, nombre string) (string, error) {
	origen, err := requerida(variable, nombre)
	if err != nil {
		return "", err
	}
	enlace, err := url.Parse(origen)
	if err != nil || (enlace.Scheme != "https" && enlace.Scheme != "http") || enlace.Host == "" {
		return "", fmt.Errorf("%s debe ser un enlace http o https, como https://d123.cloudfront.net: %q", nombre, origen)
	}
	return strings.TrimSuffix(origen, "/"), nil
}

func leerCache(variable func(string) string) (*valkey.Configuracion, error) {
	direccion := variable("CACHE_DIRECCION")
	if direccion == "" {
		return nil, nil
	}
	contrasena, err := requerida(variable, "CACHE_CONTRASENA")
	if err != nil {
		return nil, err
	}
	cache := valkey.Configuracion{Direccion: direccion, Contrasena: contrasena, TLS: true}
	if texto := variable("CACHE_TLS"); texto != "" {
		cache.TLS, err = strconv.ParseBool(texto)
		if err != nil {
			return nil, fmt.Errorf("CACHE_TLS debe ser true o false: %w", err)
		}
	}
	return &cache, nil
}

func requerida(variable func(string) string, nombre string) (string, error) {
	valor := variable(nombre)
	if valor == "" {
		return "", fmt.Errorf("falta la variable de entorno %s", nombre)
	}
	return valor, nil
}
