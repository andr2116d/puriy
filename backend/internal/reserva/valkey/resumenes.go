package valkey

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	valkeygo "github.com/valkey-io/valkey-go"

	"github.com/andr2116d/puriy/backend/internal/reserva/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

const (
	vigenciaDelResumen = 5 * time.Minute
	// esperaDelResumen es lo más que se espera a Valkey: si tarda más, el resumen sale de la base.
	esperaDelResumen = 200 * time.Millisecond
)

var _ aplicacion.Resumenes = (*Resumenes)(nil)

// Resumenes recibe cómo pedir el cliente de Valkey, que es nil mientras la conexión no se logra. Un
// error de Valkey nunca llega al pasajero: solo se registra.
type Resumenes struct {
	cliente func() valkeygo.Client
}

func NuevosResumenes(cliente func() valkeygo.Client) *Resumenes {
	return &Resumenes{cliente: cliente}
}

// llaveResumen lleva la versión de resumenGuardado: si cambia su forma, se sube y lo viejo deja de
// leerse.
func llaveResumen(titular string) string { return "reserva:resumen:v1:" + titular }

// resumenGuardado tiene su propia forma para que el dominio no lleve etiquetas de JSON.
type resumenGuardado struct {
	Viajes        int    `json:"viajes"`
	TotalCentimos int64  `json:"totalCentimos"`
	Origen        string `json:"origen"`
	Destino       string `json:"destino"`
	Veces         int    `json:"veces"`
	TipoMasUsado  string `json:"tipoMasUsado"`
}

func (r *Resumenes) Leer(ctx context.Context, titular string) (dominio.ResumenDeViajes, bool) {
	cliente := r.cliente()
	if cliente == nil {
		return dominio.ResumenDeViajes{}, false
	}
	ctx, cancelar := context.WithTimeout(ctx, esperaDelResumen)
	defer cancelar()
	var g resumenGuardado
	datos, err := cliente.Do(ctx, cliente.B().Get().Key(llaveResumen(titular)).Build()).AsBytes()
	if valkeygo.IsValkeyNil(err) {
		return dominio.ResumenDeViajes{}, false
	}
	if err == nil {
		err = json.Unmarshal(datos, &g)
	}
	if err != nil {
		slog.WarnContext(ctx, "no se pudo leer el resumen guardado; se lee de la base", "error", err)
		return dominio.ResumenDeViajes{}, false
	}
	return dominio.ResumenDeViajes{
		Viajes: g.Viajes, TotalCentimos: g.TotalCentimos, TipoMasUsado: g.TipoMasUsado,
		RutaFrecuente: dominio.RutaFrecuente{Origen: g.Origen, Destino: g.Destino, Veces: g.Veces},
	}, true
}

func (r *Resumenes) Guardar(ctx context.Context, titular string, resumen dominio.ResumenDeViajes) {
	cliente := r.cliente()
	if cliente == nil {
		return
	}
	ruta := resumen.RutaFrecuente
	datos, err := json.Marshal(resumenGuardado{resumen.Viajes, resumen.TotalCentimos, ruta.Origen, ruta.Destino, ruta.Veces, resumen.TipoMasUsado})
	if err == nil {
		ctx, cancelar := context.WithTimeout(ctx, esperaDelResumen)
		defer cancelar()
		err = cliente.Do(ctx, cliente.B().Set().Key(llaveResumen(titular)).Value(valkeygo.BinaryString(datos)).Px(vigenciaDelResumen).Build()).Error()
	}
	if err != nil {
		slog.WarnContext(ctx, "no se pudo guardar el resumen", "error", err)
	}
}

func (r *Resumenes) Olvidar(ctx context.Context, titular string) {
	cliente := r.cliente()
	if cliente == nil {
		return
	}
	ctx, cancelar := context.WithTimeout(ctx, esperaDelResumen)
	defer cancelar()
	if err := cliente.Do(ctx, cliente.B().Del().Key(llaveResumen(titular)).Build()).Error(); err != nil {
		slog.WarnContext(ctx, "no se pudo borrar el resumen guardado; vence solo en unos minutos", "error", err)
	}
}
