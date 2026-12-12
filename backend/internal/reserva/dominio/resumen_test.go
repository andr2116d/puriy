package dominio_test

import (
	"testing"

	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

func viajeParaResumen(origen, destino string, centimos int64, estado dominio.EstadoDeViaje, asientos ...int) dominio.Viaje {
	viaje := dominio.Viaje{Origen: origen, Destino: destino, TotalCentimos: centimos, Estado: estado}
	for _, numero := range asientos {
		viaje.Asientos = append(viaje.Asientos, dominio.AsientoDeViaje{Numero: numero})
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
			viajeParaResumen("Lima", "Trujillo", 10000, dominio.ViajePagado, 1),
			viajeParaResumen("Lima", "Trujillo", 25050, dominio.ViajeEmbarcado, 2),
			viajeParaResumen("Lima", "Trujillo", 99900, dominio.ViajeAnulado, 3),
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
			viajeParaResumen("Lima", "Trujillo", 100, dominio.ViajePagado, 1),
			viajeParaResumen("Lima", "Trujillo", 100, dominio.ViajeEmbarcado, 1),
			viajeParaResumen("Trujillo", "Lima", 100, dominio.ViajePagado, 1),
			viajeParaResumen("Lima", "Chiclayo", 100, dominio.ViajeAnulado, 1),
			viajeParaResumen("Lima", "Chiclayo", 100, dominio.ViajeAnulado, 1),
			viajeParaResumen("Lima", "Chiclayo", 100, dominio.ViajeAnulado, 1),
		})
		quiere := dominio.RutaFrecuente{Origen: "Lima", Destino: "Trujillo", Veces: 2}
		if resumen.RutaFrecuente != quiere {
			t.Fatalf("ruta frecuente = %+v, quiere %+v", resumen.RutaFrecuente, quiere)
		}
	})

	t.Run("el asiento más usado es el que más se repite y ignora los anulados", func(t *testing.T) {
		resumen := dominio.ResumirViajes([]dominio.Viaje{
			viajeParaResumen("Lima", "Trujillo", 100, dominio.ViajePagado, 5, 6),
			viajeParaResumen("Lima", "Trujillo", 100, dominio.ViajeEmbarcado, 5),
			viajeParaResumen("Lima", "Trujillo", 100, dominio.ViajePagado, 5, 7),
			viajeParaResumen("Lima", "Trujillo", 100, dominio.ViajePagado, 7),
			viajeParaResumen("Lima", "Trujillo", 100, dominio.ViajeAnulado, 9, 9, 9, 9),
		})
		if resumen.AsientoMasUsado != 5 {
			t.Fatalf("asiento más usado = %d, quiere 5", resumen.AsientoMasUsado)
		}
	})

	t.Run("en un empate gana el asiento menor y la ruta que va primero por origen y destino", func(t *testing.T) {
		resumen := dominio.ResumirViajes([]dominio.Viaje{
			viajeParaResumen("Trujillo", "Lima", 100, dominio.ViajePagado, 12),
			viajeParaResumen("Lima", "Trujillo", 100, dominio.ViajePagado, 3),
		})
		if resumen.AsientoMasUsado != 3 {
			t.Errorf("asiento más usado = %d, quiere 3", resumen.AsientoMasUsado)
		}
		quiere := dominio.RutaFrecuente{Origen: "Lima", Destino: "Trujillo", Veces: 1}
		if resumen.RutaFrecuente != quiere {
			t.Errorf("ruta frecuente = %+v, quiere %+v", resumen.RutaFrecuente, quiere)
		}
	})
}
