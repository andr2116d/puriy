package cola_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"github.com/aws/aws-lambda-go/events"
	"github.com/google/go-cmp/cmp"

	"github.com/andr2116d/puriy/backend/internal/reserva/cola"
	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

type vinculacionEnMemoria struct {
	cuentas []dominio.CuentaConfirmada
	falla   string
}

func (v *vinculacionEnMemoria) Vincular(_ context.Context, cuenta dominio.CuentaConfirmada) (int, error) {
	if cuenta.UsuarioID == v.falla {
		return 0, errors.New("sin base")
	}
	v.cuentas = append(v.cuentas, cuenta)
	return 1, nil
}

func eventoDeCuenta(id, tipo, cuerpo string) events.SQSMessage {
	return events.SQSMessage{
		MessageId: id, Body: cuerpo, Attributes: map[string]string{"MessageGroupId": id},
		MessageAttributes: map[string]events.SQSMessageAttribute{"tipo": {StringValue: &tipo, DataType: "String"}},
	}
}

func TestManejarCuentas(t *testing.T) {
	var registro bytes.Buffer
	anterior := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&registro, nil)))
	t.Cleanup(func() { slog.SetDefault(anterior) })
	vinculacion := &vinculacionEnMemoria{falla: "sub-2"}
	lote := events.SQSEvent{Records: []events.SQSMessage{
		eventoDeCuenta("a", "CuentaConfirmada", `{"usuarioId":"sub-1","correo":"ana@correo.test","tipoDocumento":"DNI","numeroDocumento":"45678912"}`),
		eventoDeCuenta("b", "CuentaConfirmada", `{"usuarioId":"sub-2","correo":"luis@correo.test","tipoDocumento":"DNI","numeroDocumento":"40000001"}`),
		eventoDeCuenta("c", "CuentaConfirmada", `no es JSON`),
		eventoDeCuenta("d", "CuentaEliminada", `{"usuarioId":"sub-3"}`),
	}}

	respuesta, err := cola.NuevoManejadorDeCuentas(vinculacion).Manejar(t.Context(), lote)

	if err != nil {
		t.Fatalf("Manejar() = %v, quiere nil", err)
	}
	quiere := []events.SQSBatchItemFailure{{ItemIdentifier: "b"}, {ItemIdentifier: "c"}}
	if diff := cmp.Diff(quiere, respuesta.BatchItemFailures); diff != "" {
		t.Errorf("fallidos (-quiere +obtenido):\n%s", diff)
	}
	quiereCuentas := []dominio.CuentaConfirmada{{UsuarioID: "sub-1", Correo: "ana@correo.test", TipoDocumento: "DNI", NumeroDocumento: "45678912"}}
	if diff := cmp.Diff(quiereCuentas, vinculacion.cuentas); diff != "" {
		t.Errorf("cuentas vinculadas (-quiere +obtenido):\n%s", diff)
	}
	for _, secreto := range []string{"ana@correo.test", "45678912", "luis@correo.test", "40000001"} {
		if strings.Contains(registro.String(), secreto) {
			t.Errorf("los logs muestran %q: %s", secreto, registro.String())
		}
	}
}
