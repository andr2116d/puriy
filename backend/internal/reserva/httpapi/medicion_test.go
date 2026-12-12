package httpapi_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	acceso "github.com/andr2116d/puriy/backend/internal/acceso/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/reserva/httpapi"
)

// La alarma del panel lee esta línea del log: si cambian su mensaje o su campo, deja de medir.
func TestElPanelAnotaCuantoTarda(t *testing.T) {
	for _, p := range []struct {
		nombre, ruta, token string
		anota               bool
	}{
		{nombre: "la lista de viajes", ruta: "/api/mis-viajes", token: "pasajera", anota: true},
		{nombre: "el resumen", ruta: "/api/mis-viajes/resumen", token: "pasajera", anota: true},
		{nombre: "quien no tiene sesión no cuenta, porque su respuesta es inmediata", ruta: "/api/mis-viajes"},
	} {
		t.Run(p.nombre, func(t *testing.T) {
			var registro bytes.Buffer
			anterior := slog.Default()
			slog.SetDefault(slog.New(slog.NewJSONHandler(&registro, nil)))
			t.Cleanup(func() { slog.SetDefault(anterior) })
			momento := ahora
			// Cada vez que se mira el reloj pasan 250 ms.
			reloj := func() time.Time { momento = momento.Add(250 * time.Millisecond); return momento }
			ruteador := http.NewServeMux()
			httpapi.Registrar(ruteador, acceso.NuevaAutorizacion(verificadorDeEmbarque{}),
				httpapi.Servicios{Viajes: &viajesEnMemoria{}, Resumen: &resumenEnMemoria{}}, 0, reloj)
			pedido := httptest.NewRequest(http.MethodGet, p.ruta, nil)
			if p.token != "" {
				pedido.Header.Set("Authorization", "Bearer "+p.token)
			}

			ruteador.ServeHTTP(httptest.NewRecorder(), pedido)

			if !p.anota {
				if registro.Len() != 0 {
					t.Errorf("log = %s, quiere ninguno", registro.String())
				}
				return
			}
			var linea struct {
				Msg        string
				Ruta       string
				DuracionMs int64
			}
			if err := json.Unmarshal(registro.Bytes(), &linea); err != nil {
				t.Fatalf("log = %q: %v", registro.String(), err)
			}
			if linea.Msg != "panel del pasajero atendido" || linea.Ruta != "GET "+p.ruta || linea.DuracionMs != 250 {
				t.Errorf("log = %+v, quiere la ruta y 250 ms", linea)
			}
		})
	}
}
