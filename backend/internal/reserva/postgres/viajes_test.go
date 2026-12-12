package postgres_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"

	"github.com/andr2116d/puriy/backend/internal/reserva/aplicacion"

	"github.com/andr2116d/puriy/backend/internal/reserva/postgres"
)

var _ aplicacion.LectorDeViajes = (*postgres.Repositorio)(nil)

// aNombreDe deja la venta a nombre del titular, como queda al comprar con sesión.
func aNombreDe(t *testing.T, pool *pgxpool.Pool, venta, titular string) {
	t.Helper()
	if _, err := pool.Exec(t.Context(), "UPDATE ventas SET titular = $1 WHERE id = $2", titular, venta); err != nil {
		t.Fatalf("pasar la venta a %s: %v", titular, err)
	}
}

func codigoDeLaVenta(t *testing.T, pool *pgxpool.Pool, venta string) (codigo string) {
	t.Helper()
	if err := pool.QueryRow(t.Context(), "SELECT codigo FROM ventas WHERE id = $1", venta).Scan(&codigo); err != nil {
		t.Fatalf("leer el código de la venta: %v", err)
	}
	return codigo
}

// asientosDe son asientos del único piso del bus de conSalida.
func asientosDe(numeros ...int) (asientos []dominio.AsientoDeViaje) {
	for _, numero := range numeros {
		asientos = append(asientos, dominio.AsientoDeViaje{Numero: numero, Piso: 1, Tipo: "Cama 160°"})
	}
	return asientos
}

func TestMisViajes(t *testing.T) {
	pool, repositorio, salida := conSalida(t)
	cuenta := dominio.TitularDeCuenta("cuenta-ana")
	pagada := conVenta(t, pool, repositorio, salida, "ana", 1, "chr_1")
	anulada := conVenta(t, pool, repositorio, salida, "luis", 2, "chr_2")
	embarcada := conVenta(t, pool, repositorio, salida, "rosa", 3, "chr_3")
	ajena := conVenta(t, pool, repositorio, salida, "marco", 4, "chr_4")
	for _, venta := range []string{pagada, anulada, embarcada} {
		aNombreDe(t, pool, venta, cuenta)
	}
	aNombreDe(t, pool, ajena, dominio.TitularDeCuenta("cuenta-otra"))
	if _, err := repositorio.Anular(t.Context(), anulada, "no viaja", "supervisor-1", ahora); err != nil {
		t.Fatalf("Anular() = %v", err)
	}
	if err := repositorio.Embarcar(t.Context(), salida, embarcada, 3, "agente-1", ahora); err != nil {
		t.Fatalf("Embarcar() = %v", err)
	}
	codigoPagada := codigoDeLaVenta(t, pool, pagada)

	leer := func(t *testing.T, cuales dominio.CualesViajes, en time.Time, limite, saltar int) map[string]dominio.Viaje {
		t.Helper()
		viajes, err := repositorio.MisViajes(t.Context(), cuenta, en, cuales, limite, saltar)
		if err != nil {
			t.Fatalf("MisViajes() = %v", err)
		}
		porCodigo := map[string]dominio.Viaje{}
		for _, viaje := range viajes {
			porCodigo[viaje.Codigo] = viaje
		}
		return porCodigo
	}

	t.Run("muestra el viaje con su ruta, su terminal, su hora, sus asientos y su total", func(t *testing.T) {
		viaje, hay := leer(t, dominio.ViajesProximos, ahora, 10, 0)[codigoPagada]
		salidaEsperada := time.Date(2027, 1, 11, 1, 0, 0, 0, time.UTC)
		if !hay || viaje.Origen != "Lima" || viaje.Destino != "Trujillo" || !viaje.SaleEn.Equal(salidaEsperada) ||
			viaje.Terminal != "Terminal Lima" ||
			!slices.Equal(viaje.Asientos, asientosDe(1)) || viaje.TotalCentimos != 4500 {
			t.Errorf("viaje = %+v (hay = %v)", viaje, hay)
		}
	})

	t.Run("un viaje anulado conserva sus asientos con su piso", func(t *testing.T) {
		viaje := leer(t, dominio.ViajesProximos, ahora, 10, 0)[codigoDeLaVenta(t, pool, anulada)]
		if !slices.Equal(viaje.Asientos, asientosDe(2)) {
			t.Errorf("asientos = %+v, quiere %+v", viaje.Asientos, asientosDe(2))
		}
	})

	t.Run("si la salida embarca en otra terminal, muestra esa", func(t *testing.T) {
		_, err := pool.Exec(t.Context(), `WITH nueva AS (INSERT INTO terminales (nombre, ciudad) VALUES ('Terminal Norte', 'Lima') RETURNING id)
			INSERT INTO terminales_de_salida (salida_id, orden, terminal_id) SELECT $1, 1, id FROM nueva`, salida)
		if err != nil {
			t.Fatalf("cambiar la terminal: %v", err)
		}
		if viaje := leer(t, dominio.ViajesProximos, ahora, 10, 0)[codigoPagada]; viaje.Terminal != "Terminal Norte" {
			t.Errorf("terminal = %q, quiere Terminal Norte", viaje.Terminal)
		}
	})

	t.Run("dice qué boletos y si el comprobante ya se pueden bajar", func(t *testing.T) {
		if viaje := leer(t, dominio.ViajesProximos, ahora, 10, 0)[codigoPagada]; !cmp.Equal(viaje.Documentos, dominio.Documentos{BoletosListos: []int{}}) {
			t.Errorf("antes de generarlos, documentos = %+v, quiere nada listo", viaje.Documentos)
		}
		conBoleto(t, pool, pagada, 1)
		conComprobanteEmitido(t, pool, pagada)

		viaje := leer(t, dominio.ViajesProximos, ahora, 10, 0)[codigoPagada]

		if quiere := (dominio.Documentos{BoletosListos: []int{1}, ComprobanteListo: true}); !cmp.Equal(viaje.Documentos, quiere) {
			t.Errorf("documentos = %+v, quiere %+v", viaje.Documentos, quiere)
		}
	})

	t.Run("dice si el viaje está pagado, anulado o embarcado", func(t *testing.T) {
		viajes := leer(t, dominio.ViajesProximos, ahora, 10, 0)
		quiere := map[string]dominio.EstadoDeViaje{
			codigoPagada:                        dominio.ViajePagado,
			codigoDeLaVenta(t, pool, anulada):   dominio.ViajeAnulado,
			codigoDeLaVenta(t, pool, embarcada): dominio.ViajeEmbarcado,
		}
		for codigo, estado := range quiere {
			if viajes[codigo].Estado != estado {
				t.Errorf("estado de %s = %q, quiere %q", codigo, viajes[codigo].Estado, estado)
			}
		}
	})

	t.Run("no muestra los viajes de otra cuenta", func(t *testing.T) {
		viajes := leer(t, dominio.ViajesProximos, ahora, 10, 0)
		if _, hay := viajes[codigoDeLaVenta(t, pool, ajena)]; hay || len(viajes) != 3 {
			t.Errorf("viajes = %d, quiere los 3 de la cuenta y ninguno ajeno", len(viajes))
		}
	})

	t.Run("lo que ya salió pasa a los anteriores y se queda 12 meses", func(t *testing.T) {
		despues := ahora.AddDate(0, 0, 3)
		if n := len(leer(t, dominio.ViajesProximos, despues, 10, 0)); n != 0 {
			t.Errorf("próximos tres días después = %d, quiere 0", n)
		}
		if n := len(leer(t, dominio.ViajesAnteriores, despues, 10, 0)); n != 3 {
			t.Errorf("anteriores tres días después = %d, quiere 3", n)
		}
		if n := len(leer(t, dominio.ViajesAnteriores, ahora.AddDate(1, 1, 0), 10, 0)); n != 0 {
			t.Errorf("anteriores trece meses después = %d, quiere 0", n)
		}
	})

	t.Run("se lee de a poco", func(t *testing.T) {
		if n := len(leer(t, dominio.ViajesProximos, ahora, 2, 0)); n != 2 {
			t.Errorf("primera página = %d, quiere 2", n)
		}
		if n := len(leer(t, dominio.ViajesProximos, ahora, 2, 2)); n != 1 {
			t.Errorf("segunda página = %d, quiere 1", n)
		}
	})
}

func TestMiViaje(t *testing.T) {
	pool, repositorio, salida := conSalida(t)
	cuenta := dominio.TitularDeCuenta("cuenta-ana")
	suya := conVenta(t, pool, repositorio, salida, "ana", 1, "chr_1")
	ajena := conVenta(t, pool, repositorio, salida, "marco", 2, "chr_2")
	aNombreDe(t, pool, suya, cuenta)
	aNombreDe(t, pool, ajena, dominio.TitularDeCuenta("cuenta-otra"))
	codigoSuyo := codigoDeLaVenta(t, pool, suya)
	codigoAjeno := codigoDeLaVenta(t, pool, ajena)

	t.Run("lee un boleto de la cuenta con su estado", func(t *testing.T) {
		viaje, err := repositorio.MiViaje(t.Context(), cuenta, codigoSuyo)

		if err != nil {
			t.Fatalf("MiViaje() = %v", err)
		}
		if viaje.Codigo != codigoSuyo || viaje.Estado != dominio.ViajePagado || !slices.Equal(viaje.Asientos, asientosDe(1)) {
			t.Errorf("MiViaje() = %+v, quiere %s pagado con el asiento 1", viaje, codigoSuyo)
		}
		if viaje.Origen == "" || viaje.Destino == "" || viaje.SaleEn.IsZero() {
			t.Errorf("MiViaje() = %+v, quiere origen, destino y hora", viaje)
		}
		if !cmp.Equal(viaje.Documentos, dominio.Documentos{BoletosListos: []int{}}) {
			t.Errorf("MiViaje() documentos = %+v, quiere nada listo", viaje.Documentos)
		}
	})

	t.Run("el boleto de otra cuenta no existe", func(t *testing.T) {
		_, err := repositorio.MiViaje(t.Context(), cuenta, codigoAjeno)

		if !errors.Is(err, dominio.ErrBoletoNoExiste) {
			t.Errorf("MiViaje() = %v, quiere ErrBoletoNoExiste", err)
		}
	})

	t.Run("un código que no existe no existe", func(t *testing.T) {
		_, err := repositorio.MiViaje(t.Context(), cuenta, "no-existe")

		if !errors.Is(err, dominio.ErrBoletoNoExiste) {
			t.Errorf("MiViaje() = %v, quiere ErrBoletoNoExiste", err)
		}
	})
}
