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

func TestViajeConPagoEnRevision(t *testing.T) {
	_, repositorio, salida := conSalida(t)
	cuenta := dominio.TitularDeCuenta("cuenta-ana")
	pago := enRevision(t, repositorio, salida, cuenta, 5, ahora)
	enRevision(t, repositorio, salida, dominio.TitularDeCuenta("cuenta-otra"), 6, ahora)
	proximos := func(t *testing.T) []dominio.Viaje {
		t.Helper()
		viajes, err := repositorio.MisViajes(t.Context(), cuenta, ahora, dominio.ViajesProximos, 10, 0)
		if err != nil {
			t.Fatalf("MisViajes() = %v", err)
		}
		return viajes
	}

	t.Run("aparece con sus asientos y sin código, porque todavía no hay venta", func(t *testing.T) {
		quiere := []dominio.Viaje{{
			Origen: "Lima", Destino: "Trujillo", Terminal: "Terminal Lima", SaleEn: time.Date(2027, 1, 11, 1, 0, 0, 0, time.UTC),
			Asientos: asientosDe(5), TotalCentimos: 4500, Estado: dominio.ViajeEnRevision,
			Documentos: dominio.Documentos{BoletosListos: []int{}},
		}}
		if diff := cmp.Diff(quiere, proximos(t)); diff != "" {
			t.Errorf("próximos (-quiere +obtiene):\n%s", diff)
		}
	})

	t.Run("al confirmarse la venta queda un solo viaje, pagado y con su código", func(t *testing.T) {
		vendido, err := repositorio.Confirmar(t.Context(), pago, "chr_5", ahora)
		if err != nil {
			t.Fatalf("Confirmar() = %v", err)
		}
		viajes := proximos(t)
		if len(viajes) != 1 || viajes[0].Estado != dominio.ViajePagado || viajes[0].Codigo != vendido.Codigo {
			t.Errorf("próximos = %+v, quiere solo %s pagado", viajes, vendido.Codigo)
		}
	})

	t.Run("un pago que no se cobró no deja ningún viaje", func(t *testing.T) {
		sinCobro := enRevision(t, repositorio, salida, cuenta+"-2", 7, ahora)
		if err := repositorio.Cancelar(t.Context(), sinCobro, dominio.Rechazado, "sin cobro", ""); err != nil {
			t.Fatalf("Cancelar() = %v", err)
		}
		if viajes, err := repositorio.MisViajes(t.Context(), cuenta+"-2", ahora, dominio.ViajesProximos, 10, 0); err != nil || len(viajes) != 0 {
			t.Errorf("MisViajes() = %+v, %v; quiere ninguno", viajes, err)
		}
	})
}

// Quien viajó mucho lee sus viajes de a diez: la última página trae solo lo que queda.
func TestMisViajesPagina3(t *testing.T) {
	pool, repositorio, salida := conSalida(t)
	cuenta := dominio.TitularDeCuenta("cuenta-ana")
	conVenta(t, pool, repositorio, salida, cuenta, 1, "chr_1")
	// Las otras 22 son copias de la primera, cada una con su pago, en la misma salida.
	_, err := pool.Exec(t.Context(), `WITH copias AS MATERIALIZED (SELECT gen_random_uuid() AS id, n FROM generate_series(1, 22) n),
		cobros AS (INSERT INTO pagos (id, compra_id, titular, salida_id, origen, destino, monto_centimos, estado, detalle)
			SELECT c.id, gen_random_uuid(), titular, salida_id, origen, destino, monto_centimos, estado, detalle FROM pagos, copias c)
		INSERT INTO ventas (codigo, pago_id, salida_id, origen, destino, titular, total_centimos, contacto, huella_correo, huella_documento)
		SELECT 'C' || lpad(c.n::text, 5, '0'), c.id, v.salida_id, v.origen, v.destino, v.titular, v.total_centimos, v.contacto, v.huella_correo, v.huella_documento
		FROM ventas v, copias c`)
	if err != nil {
		t.Fatalf("crear los viajes: %v", err)
	}
	misViajes := aplicacion.NuevosMisViajes(repositorio, func() time.Time { return ahora.AddDate(0, 1, 0) })

	vistos := map[string]bool{}
	for pagina, quiere := range []int{10, 10, 3} {
		leida, err := misViajes.Listar(t.Context(), "cuenta-ana", dominio.ViajesAnteriores, pagina+1)
		if err != nil {
			t.Fatalf("Listar(página %d) = %v", pagina+1, err)
		}
		if len(leida.Viajes) != quiere || leida.HayMas != (pagina < 2) {
			t.Errorf("página %d = %d viajes y hay más = %v, quiere %d y %v", pagina+1, len(leida.Viajes), leida.HayMas, quiere, pagina < 2)
		}
		for _, viaje := range leida.Viajes {
			vistos[viaje.Codigo] = true
		}
	}
	if len(vistos) != 23 {
		t.Errorf("viajes distintos = %d, quiere 23: ninguno repetido ni perdido entre páginas", len(vistos))
	}
}
