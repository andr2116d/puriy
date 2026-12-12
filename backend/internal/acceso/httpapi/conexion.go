package httpapi

import (
	"net"
	"net/http"
	"strings"
)

// Conexion es la IP de quien hace el pedido, con la que se cuentan sus intentos. Detrás de CloudFront y
// del balanceador se toma la que agregó el primer salto de confianza: lo que está más a la izquierda
// de X-Forwarded-For lo puede escribir cualquiera. proxiesConfiables es 0 en local, donde nadie
// agrega IPs.
func Conexion(r *http.Request, proxiesConfiables int) string {
	if proxiesConfiables > 0 {
		saltos := strings.Split(r.Header.Get("X-Forwarded-For"), ",")
		if len(saltos) >= proxiesConfiables {
			if ip := strings.TrimSpace(saltos[len(saltos)-proxiesConfiables]); ip != "" {
				return ip
			}
		}
	}
	ip, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return ip
}
