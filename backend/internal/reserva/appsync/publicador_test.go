package appsync_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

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
			var cuerpo, firma, ruta string
			servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				leido, _ := io.ReadAll(r.Body)
				cuerpo, firma, ruta = string(leido), r.Header.Get("Authorization"), r.URL.Path
				w.WriteHeader(p.estado)
				_, _ = io.WriteString(w, p.respuesta)
			}))
			defer servidor.Close()
			publicador := appsync.NuevoPublicador(servidor.Client(), servidor.URL+"/event", "sa-east-1", credentials.NewStaticCredentialsProvider("id", "secreto", ""))

			err := publicador.Publicar(t.Context(), 7, []byte(`{"asiento":12}`))

			if (err != nil) != p.falla {
				t.Errorf("Publicar() = %v, quiere error: %v", err, p.falla)
			}
			if ruta != "/event" || cuerpo != `{"channel":"salidas/7","events":["{\"asiento\":12}"]}` {
				t.Errorf("pedido a %s con %s", ruta, cuerpo)
			}
			if !strings.Contains(firma, "/sa-east-1/appsync/aws4_request") {
				t.Errorf("firma = %q, quiere una firma de IAM para appsync", firma)
			}
		})
	}
}
