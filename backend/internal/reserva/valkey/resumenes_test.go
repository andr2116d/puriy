package valkey_test

import (
	"testing"
	"time"

	valkeygo "github.com/valkey-io/valkey-go"

	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
	"github.com/andr2116d/puriy/backend/internal/reserva/valkey"
)

func TestResumenes(t *testing.T) {
	cliente := nuevoValkey(t)
	resumenes := valkey.NuevosResumenes(func() valkeygo.Client { return cliente })
	titular := dominio.TitularDeCuenta("ana")
	resumen := dominio.ResumenDeViajes{
		Viajes: 3, TotalCentimos: 13500, TipoMasUsado: "Cama 160°",
		RutaFrecuente: dominio.RutaFrecuente{Origen: "Lima", Destino: "Trujillo", Veces: 2},
	}
	resumenes.Guardar(t.Context(), titular, resumen)

	t.Run("devuelve lo guardado de esa cuenta durante 5 minutos", func(t *testing.T) {
		if guardado, hay := resumenes.Leer(t.Context(), titular); !hay || guardado != resumen {
			t.Errorf("Leer() = %+v, %v; quiere %+v", guardado, hay, resumen)
		}
		ms, err := cliente.Do(t.Context(), cliente.B().Pttl().Key("reserva:resumen:v1:"+titular).Build()).AsInt64()
		if queda := time.Duration(ms) * time.Millisecond; err != nil || queda <= 4*time.Minute || queda > 5*time.Minute {
			t.Errorf("vence en %v, %v; quiere cerca de 5 minutos", queda, err)
		}
	})

	t.Run("otra cuenta no lo ve", func(t *testing.T) {
		if guardado, hay := resumenes.Leer(t.Context(), dominio.TitularDeCuenta("beto")); hay {
			t.Errorf("Leer(beto) = %+v, quiere nada", guardado)
		}
	})

	t.Run("una forma que no se entiende cuenta como no guardado", func(t *testing.T) {
		otra := dominio.TitularDeCuenta("rota")
		if err := cliente.Do(t.Context(), cliente.B().Set().Key("reserva:resumen:v1:"+otra).Value("{").Build()).Error(); err != nil {
			t.Fatalf("SET = %v", err)
		}
		if _, hay := resumenes.Leer(t.Context(), otra); hay {
			t.Error("Leer() encontró un resumen roto")
		}
	})

	t.Run("olvidar borra solo el de esa cuenta", func(t *testing.T) {
		otra := dominio.TitularDeCuenta("caro")
		resumenes.Guardar(t.Context(), otra, resumen)

		resumenes.Olvidar(t.Context(), titular)

		if _, hay := resumenes.Leer(t.Context(), titular); hay {
			t.Error("Leer() encontró el resumen olvidado")
		}
		if _, hay := resumenes.Leer(t.Context(), otra); !hay {
			t.Error("Olvidar() borró el resumen de otra cuenta")
		}
	})
}

func TestResumenesSinValkey(t *testing.T) {
	resumenes := valkey.NuevosResumenes(func() valkeygo.Client { return nil })

	resumenes.Guardar(t.Context(), "cuenta:ana", dominio.ResumenDeViajes{Viajes: 1})
	resumenes.Olvidar(t.Context(), "cuenta:ana")

	if _, hay := resumenes.Leer(t.Context(), "cuenta:ana"); hay {
		t.Error("Leer() encontró algo sin Valkey")
	}
}
