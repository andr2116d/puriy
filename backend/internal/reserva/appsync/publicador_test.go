package appsync_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/credentials"

	"github.com/andr2116d/puriy/backend/internal/reserva/appsync"
)

func TestPublicar(t *testing.T) {
	pruebas := []struct {
		nombre    string
		estado    int
		respuesta string
		falla     bool
	}{
		{nombre: "publicado", estado: http.StatusOK, respuesta: `{"successful":[{"index":0}],"failed":[]}`},
		{nombre: "AppSync rechaza el pedido", estado: http.StatusForbidden, respuesta: `{}`, falla: true},
		{nombre: "AppSync no entrega el evento", estado: http.StatusOK, respuesta: `{"failed":[{"index":0}]}`, falla: true},
	}
	for _, p := range pruebas {
		t.Run(p.nombre, func(t *testing.T) {
			var cuerpo, firma, ruta, fechaFirmada string
			servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				leido, _ := io.ReadAll(r.Body)
				cuerpo, firma, ruta, fechaFirmada = string(leido), r.Header.Get("Authorization"), r.URL.Path, r.Header.Get("X-Amz-Date")
				w.WriteHeader(p.estado)
				_, _ = io.WriteString(w, p.respuesta)
			}))
			defer servidor.Close()
			ahora := time.Date(2027, 1, 10, 15, 4, 5, 0, time.UTC)
			publicador := appsync.NuevoPublicador(servidor.Client(), servidor.URL+"/event", "sa-east-1", credentials.NewStaticCredentialsProvider("id", "secreto", ""), func() time.Time { return ahora })

			err := publicador.Publicar(t.Context(), 7, []byte(`{"asiento":12}`))

			if (err != nil) != p.falla {
				t.Errorf("Publicar() = %v, quiere error: %v", err, p.falla)
			}
			if ruta != "/event" || cuerpo != `{"channel":"salidas/7","events":["{\"asiento\":12}"]}` {
				t.Errorf("pedido a %s con %s", ruta, cuerpo)
			}
			if !strings.Contains(firma, "20270110/sa-east-1/appsync/aws4_request") || fechaFirmada != "20270110T150405Z" {
				t.Errorf("firma = %q con fecha %q, quiere una firma de IAM para appsync con la hora del reloj", firma, fechaFirmada)
			}
		})
	}
}
