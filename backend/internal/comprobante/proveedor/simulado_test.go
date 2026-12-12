package proveedor_test

import (
	"bytes"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/andr2116d/puriy/backend/internal/comprobante/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/comprobante/proveedor"
)

var _ aplicacion.Proveedor = (*proveedor.Simulado)(nil)

var aceptado = time.Date(2027, 1, 5, 15, 31, 0, 0, time.UTC)

func reloj() time.Time { return aceptado }

func TestSimulado(t *testing.T) {
	t.Run("no arranca sin la credencial del proveedor", func(t *testing.T) {
		if _, err := proveedor.NuevoSimulado("", false, reloj); !errors.Is(err, proveedor.ErrSinCredencial) {
			t.Errorf("NuevoSimulado() = %v, quiere ErrSinCredencial", err)
		}
	})

	t.Run("devuelve el PDF, el XML y la constancia de aceptación", func(t *testing.T) {
		simulado, _ := proveedor.NuevoSimulado("token", false, reloj)

		archivos, err := simulado.Emitir(t.Context(), boleta())
		if err != nil {
			t.Fatalf("Emitir() = %v", err)
		}

		if !bytes.HasPrefix(archivos.PDF, []byte("%PDF")) || !bytes.Contains(archivos.XML, []byte("<cbc:ID>B001-27</cbc:ID>")) {
			t.Error("el PDF o el XML no son los del comprobante")
		}
		constancia := string(archivos.Constancia)
		for _, parte := range []string{"<ApplicationResponse ", "<cbc:IssueDate>2027-01-05</cbc:IssueDate>", "<cbc:IssueTime>10:31:00</cbc:IssueTime>",
			"<cbc:ReferenceID>B001-27</cbc:ReferenceID>", "<cbc:ResponseCode>0</cbc:ResponseCode>", "<cbc:Description>La Boleta numero B001-27, ha sido aceptada</cbc:Description>"} {
			if !strings.Contains(constancia, parte) {
				t.Errorf("falta %s en la constancia:\n%s", parte, constancia)
			}
		}
	})

	t.Run("consulta la razón social del RUC para la factura", func(t *testing.T) {
		simulado, _ := proveedor.NuevoSimulado("token", false, reloj)

		archivos, err := simulado.Emitir(t.Context(), factura())
		if err != nil {
			t.Fatalf("Emitir() = %v", err)
		}

		if !bytes.Contains(archivos.XML, []byte("<cbc:RegistrationName>EMPRESA DE PRUEBA S.A.C.</cbc:RegistrationName>")) || !bytes.Contains(archivos.Constancia, []byte("La Factura numero F001-27")) {
			t.Errorf("la factura no lleva la razón social consultada:\n%s", archivos.XML)
		}
	})

	t.Run("la nota de crédito tiene su propia constancia", func(t *testing.T) {
		simulado, _ := proveedor.NuevoSimulado("token", false, reloj)

		archivos, err := simulado.Emitir(t.Context(), nota())
		if err != nil || !bytes.Contains(archivos.Constancia, []byte("La Nota de Credito numero B001-28, ha sido aceptada")) {
			t.Errorf("Emitir() = %v, constancia:\n%s", err, archivos.Constancia)
		}
	})

	t.Run("recibir dos veces el mismo comprobante devuelve los mismos archivos", func(t *testing.T) {
		simulado, _ := proveedor.NuevoSimulado("token", false, reloj)

		primero, _ := simulado.Emitir(t.Context(), boleta())
		segundo, _ := simulado.Emitir(t.Context(), boleta())

		if !bytes.Equal(primero.XML, segundo.XML) || !bytes.Equal(primero.Constancia, segundo.Constancia) {
			t.Error("el reenvío dio otros archivos")
		}
	})

	t.Run("caído responde como un 503", func(t *testing.T) {
		simulado, _ := proveedor.NuevoSimulado("token", true, reloj)

		if _, err := simulado.Emitir(t.Context(), boleta()); !errors.Is(err, proveedor.ErrNoDisponible) {
			t.Errorf("Emitir() = %v, quiere ErrNoDisponible", err)
		}
	})
}
