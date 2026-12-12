package httpapi_test

import (
	"net/http/httptest"
	"testing"

	"github.com/andr2116d/puriy/backend/internal/acceso/httpapi"
)

func TestConexion(t *testing.T) {
	pruebas := []struct {
		nombre  string
		proxies int
		reenvio string
		quiere  string
	}{
		{nombre: "sin proxies es quien se conecta", quiere: "10.0.0.5"},
		{nombre: "sin proxies no se cree en X-Forwarded-For", reenvio: "1.1.1.1", quiere: "10.0.0.5"},
		{nombre: "detrás de CloudFront y el balanceador", proxies: 2, reenvio: "200.1.1.1, 130.176.0.9", quiere: "200.1.1.1"},
		{nombre: "lo que la persona inventa queda a la izquierda", proxies: 2, reenvio: "9.9.9.9, 200.1.1.1, 130.176.0.9", quiere: "200.1.1.1"},
		{nombre: "con menos saltos de los esperados es quien se conecta", proxies: 2, reenvio: "130.176.0.9", quiere: "10.0.0.5"},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			pedido := httptest.NewRequest("GET", "/", nil)
			pedido.RemoteAddr = "10.0.0.5:51234"
			if p.reenvio != "" {
				pedido.Header.Set("X-Forwarded-For", p.reenvio)
			}

			if obtenida := httpapi.Conexion(pedido, p.proxies); obtenida != p.quiere {
				t.Errorf("Conexion(%q, %d) = %q, quiere %q", p.reenvio, p.proxies, obtenida, p.quiere)
			}
		})
	}
}
