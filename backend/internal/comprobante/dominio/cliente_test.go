package dominio_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/andr2116d/puriy/backend/internal/comprobante/dominio"
)

var ana = dominio.Pasajero{TipoDocumento: "DNI", NumeroDocumento: "45678912", Nombres: "Ana María", Apellidos: "Quispe Rojas"}

// CP03: con RUC sale factura y sin RUC sale boleta.
func TestElegir(t *testing.T) {
	casos := []struct {
		nombre  string
		ruc     string
		quiere  dominio.Tipo
		cliente dominio.Cliente
	}{
		{"sin RUC es boleta al primer pasajero", "", dominio.Boleta, dominio.Cliente{TipoDocumento: "DNI", NumeroDocumento: "45678912", Nombre: "Ana María Quispe Rojas"}},
		{"con RUC es factura a la empresa", "20123456789", dominio.Factura, dominio.Cliente{TipoDocumento: "RUC", NumeroDocumento: "20123456789"}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			tipo, cliente := dominio.Elegir(c.ruc, ana)
			if tipo != c.quiere {
				t.Errorf("tipo = %q, quiere %q", tipo, c.quiere)
			}
			if diff := cmp.Diff(c.cliente, cliente); diff != "" {
				t.Errorf("cliente (-quiere +obtiene):\n%s", diff)
			}
		})
	}
}

func TestSerieDe(t *testing.T) {
	casos := map[dominio.Tipo]string{dominio.Boleta: "B001", dominio.Factura: "F001"}
	for tipo, quiere := range casos {
		if serie := dominio.SerieDe(tipo); serie != quiere {
			t.Errorf("SerieDe(%q) = %q, quiere %q", tipo, serie, quiere)
		}
	}
}

func TestCodigoSUNATDelDocumento(t *testing.T) {
	casos := map[string]string{"DNI": "1", "CE": "4", "RUC": "6", "PAS": "7"}
	for documento, quiere := range casos {
		cliente := dominio.Cliente{TipoDocumento: documento}
		if codigo := cliente.CodigoSUNAT(); codigo != quiere {
			t.Errorf("CodigoSUNAT de %s = %q, quiere %q", documento, codigo, quiere)
		}
	}
}
