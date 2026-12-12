package dominio_test

import (
	"testing"

	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

func viajeParaResumen(origen, destino string, centimos int64, estado dominio.EstadoDeViaje, tipos ...string) dominio.Viaje {
	viaje := dominio.Viaje{Origen: origen, Destino: destino, TotalCentimos: centimos, Estado: estado}
	for _, tipo := range tipos {
		viaje.Asientos = append(viaje.Asientos, dominio.AsientoDeViaje{Tipo: tipo})
	}
	return viaje
}

func TestResumirViajes(t *testing.T) {
	t.Run("sin viajes el resumen queda en cero", func(t *testing.T) {
		resumen := dominio.ResumirViajes(nil)
		if resumen != (dominio.ResumenDeViajes{}) {
			t.Fatalf("resumen = %+v, quiere uno vacío", resumen)
		}
	})

	t.Run("cuenta los viajes y suma lo gastado sin contar los anulados", func(t *testing.T) {
		resumen := dominio.ResumirViajes([]dominio.Viaje{
			viajeParaResumen("Lima", "Trujillo", 10000, dominio.ViajePagado, "Semicama"),
			viajeParaResumen("Lima", "Trujillo", 25050, dominio.ViajeEmbarcado, "Semicama"),
			viajeParaResumen("Lima", "Trujillo", 99900, dominio.ViajeAnulado, "Semicama"),
		})
		if resumen.Viajes != 2 {
			t.Errorf("viajes = %d, quiere 2", resumen.Viajes)
		}
		if resumen.TotalCentimos != 35050 {
			t.Errorf("total = %d, quiere 35050", resumen.TotalCentimos)
		}
	})

	t.Run("la ruta frecuente es la que más se repite en ese sentido y ignora los anulados", func(t *testing.T) {
		resumen := dominio.ResumirViajes([]dominio.Viaje{
			viajeParaResumen("Lima", "Trujillo", 100, dominio.ViajePagado, "Semicama"),
			viajeParaResumen("Lima", "Trujillo", 100, dominio.ViajeEmbarcado, "Semicama"),
			viajeParaResumen("Trujillo", "Lima", 100, dominio.ViajePagado, "Semicama"),
			viajeParaResumen("Lima", "Chiclayo", 100, dominio.ViajeAnulado, "Semicama"),
			viajeParaResumen("Lima", "Chiclayo", 100, dominio.ViajeAnulado, "Semicama"),
			viajeParaResumen("Lima", "Chiclayo", 100, dominio.ViajeAnulado, "Semicama"),
		})
		quiere := dominio.RutaFrecuente{Origen: "Lima", Destino: "Trujillo", Veces: 2}
		if resumen.RutaFrecuente != quiere {
			t.Fatalf("ruta frecuente = %+v, quiere %+v", resumen.RutaFrecuente, quiere)
		}
	})

	t.Run("el tipo de asiento más usado es el que más se repite y ignora los anulados", func(t *testing.T) {
		resumen := dominio.ResumirViajes([]dominio.Viaje{
			viajeParaResumen("Lima", "Trujillo", 100, dominio.ViajePagado, "Cama 160°", "Semicama"),
			viajeParaResumen("Lima", "Trujillo", 100, dominio.ViajeEmbarcado, "Cama 160°"),
			viajeParaResumen("Lima", "Trujillo", 100, dominio.ViajeAnulado, "Semicama", "Semicama", "Semicama"),
		})
		if resumen.TipoMasUsado != "Cama 160°" {
			t.Fatalf("tipo más usado = %q, quiere Cama 160°", resumen.TipoMasUsado)
		}
	})

	t.Run("un asiento del que ya no se sabe el tipo no gana", func(t *testing.T) {
		resumen := dominio.ResumirViajes([]dominio.Viaje{viajeParaResumen("Lima", "Trujillo", 100, dominio.ViajePagado, "", "", "Semicama")})
		if resumen.TipoMasUsado != "Semicama" {
			t.Fatalf("tipo más usado = %q, quiere Semicama", resumen.TipoMasUsado)
		}
	})

	t.Run("tres viajes de S/ 45.00 y uno anulado suman S/ 135.00", func(t *testing.T) {
		resumen := dominio.ResumirViajes([]dominio.Viaje{
			viajeParaResumen("Lima", "Trujillo", 4500, dominio.ViajePagado, "Semicama"),
			viajeParaResumen("Lima", "Trujillo", 4500, dominio.ViajeEmbarcado, "Semicama"),
			viajeParaResumen("Trujillo", "Lima", 4500, dominio.ViajePagado, "Semicama"),
			viajeParaResumen("Lima", "Trujillo", 4500, dominio.ViajeAnulado, "Semicama"),
		})
		if resumen.Viajes != 3 || resumen.TotalCentimos != 13500 {
			t.Errorf("resumen = %d viajes y %d céntimos, quiere 3 y 13500", resumen.Viajes, resumen.TotalCentimos)
		}
	})

	t.Run("un pago en revisión no cuenta, porque no se sabe si se cobró", func(t *testing.T) {
		resumen := dominio.ResumirViajes([]dominio.Viaje{viajeParaResumen("Lima", "Trujillo", 4500, dominio.ViajeEnRevision, "Semicama")})
		if resumen != (dominio.ResumenDeViajes{}) {
			t.Errorf("resumen = %+v, quiere uno vacío", resumen)
		}
	})

	t.Run("en un empate gana el primer tipo por orden alfabético y la ruta que va primero por origen y destino", func(t *testing.T) {
		resumen := dominio.ResumirViajes([]dominio.Viaje{
			viajeParaResumen("Trujillo", "Lima", 100, dominio.ViajePagado, "Semicama"),
			viajeParaResumen("Lima", "Trujillo", 100, dominio.ViajePagado, "Cama 160°"),
		})
		if resumen.TipoMasUsado != "Cama 160°" {
			t.Errorf("tipo más usado = %q, quiere Cama 160°", resumen.TipoMasUsado)
		}
		quiere := dominio.RutaFrecuente{Origen: "Lima", Destino: "Trujillo", Veces: 1}
		if resumen.RutaFrecuente != quiere {
			t.Errorf("ruta frecuente = %+v, quiere %+v", resumen.RutaFrecuente, quiere)
		}
	})
}
