package httpapi

import (
	"log/slog"
	"net/http"
)

// medirPanel anota cuánto tardó cada pedido del panel del pasajero. CloudWatch cuenta esta línea por su
// mensaje y su duracionMs, y avisa si el p95 pasa de 2 segundos. No dice de quién es el panel.
func (m manejador) medirPanel(siguiente http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		inicio := m.ahora()
		siguiente(w, r)
		slog.InfoContext(r.Context(), "panel del pasajero atendido", "ruta", r.Pattern, "duracionMs", m.ahora().Sub(inicio).Milliseconds())
	}
}
