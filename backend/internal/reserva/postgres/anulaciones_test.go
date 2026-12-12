package postgres_test

import (
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/jackc/pgx/v5/pgxpool"

	caja "github.com/andr2116d/puriy/backend/internal/caja/dominio"
	cajapostgres "github.com/andr2116d/puriy/backend/internal/caja/postgres"
	"github.com/andr2116d/puriy/backend/internal/reserva/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
	"github.com/andr2116d/puriy/backend/internal/reserva/postgres"
)

var (
	_ aplicacion.Anulador     = (*postgres.Repositorio)(nil)
	_ aplicacion.Devoluciones = (*postgres.Repositorio)(nil)
)

// conVenta deja una venta de un asiento, cobrada con el cargo dado (vacío si fue en efectivo), y
// devuelve su id.
func conVenta(t *testing.T, pool *pgxpool.Pool, r *postgres.Repositorio, salida int64, titular string, asiento int, cargo string) string {
	t.Helper()
	compra := conPasajero(t, r, salida, titular, asiento, "dni-"+titular, ahora)
	pago, _, err := r.Iniciar(t.Context(), compra.ID, titular, ahora)
	if err != nil {
		t.Fatalf("Iniciar() = %v", err)
	}
	vendido, err := r.Confirmar(t.Context(), pago, cargo, ahora)
	if err != nil {
		t.Fatalf("Confirmar() = %v", err)
	}
	var id string
	if err := pool.QueryRow(t.Context(), "SELECT id FROM ventas WHERE codigo = $1", vendido.Codigo).Scan(&id); err != nil {
		t.Fatalf("leer la venta: %v", err)
	}
	return id
}

// contarDe cuenta las filas de una consulta que recibe el id de la venta como $1.
func contarDe(t *testing.T, pool *pgxpool.Pool, sql, venta string) (n int) {
	t.Helper()
	if err := pool.QueryRow(t.Context(), sql, venta).Scan(&n); err != nil {
		t.Fatalf("QueryRow(%q) = %v", sql, err)
	}
	return n
}

func estadoDelPago(t *testing.T, pool *pgxpool.Pool, venta string) (estado string) {
	t.Helper()
	err := pool.QueryRow(t.Context(), "SELECT p.estado FROM pagos p JOIN ventas v ON v.pago_id = p.id WHERE v.id = $1", venta).Scan(&estado)
	if err != nil {
		t.Fatalf("leer el pago: %v", err)
	}
	return estado
}

func TestAnularVenta(t *testing.T) {
	pool, repositorio, salida := conSalida(t)
	venta := conVenta(t, pool, repositorio, salida, "ana", 1, "chr_1")

	anulada, err := repositorio.Anular(t.Context(), venta, "el pasajero no viaja", "supervisor-1", ahora)
	if quiere := (dominio.VentaAnulada{Titular: "ana", Medio: caja.EnLinea, CargoID: "chr_1"}); err != nil || anulada != quiere {
		t.Fatalf("Anular() = (%+v, %v), quiere %+v", anulada, err, quiere)
	}

	t.Run("guarda quién anuló y por qué", func(t *testing.T) {
		const sql = "SELECT count(*) FROM anulaciones WHERE venta_id = $1 AND motivo = 'el pasajero no viaja' AND hecho_por = 'supervisor-1'"
		if n := contarDe(t, pool, sql, venta); n != 1 {
			t.Errorf("anulaciones = %d, quiere 1", n)
		}
	})

	t.Run("libera el asiento, avisa al mapa y guarda su copia", func(t *testing.T) {
		for sql, quiere := range map[string]int{
			"SELECT count(*) FROM asientos_vendidos WHERE venta_id = $1":                                                  0,
			"SELECT count(*) FROM asientos_anulados WHERE venta_id = $1 AND precio_centimos = 4500 AND datos IS NOT NULL": 1,
		} {
			if n := contarDe(t, pool, sql, venta); n != quiere {
				t.Errorf("%s = %d, quiere %d", sql, n, quiere)
			}
		}
		if n := contar(t, pool, "SELECT count(*) FROM eventos WHERE tipo = 'AsientoLiberado'"); n != 1 {
			t.Errorf("avisos de asiento liberado = %d, quiere 1", n)
		}
	})

	t.Run("deja VentaAnulada con el motivo para la nota de crédito", func(t *testing.T) {
		var motivo string
		err := pool.QueryRow(t.Context(), "SELECT datos->>'motivo' FROM eventos WHERE tipo = 'VentaAnulada' AND datos->>'ventaId' = $1", venta).Scan(&motivo)
		if err != nil || motivo != "el pasajero no viaja" {
			t.Errorf("VentaAnulada = (%q, %v), quiere el motivo", motivo, err)
		}
	})

	t.Run("el asiento liberado se puede volver a apartar", func(t *testing.T) {
		if _, err := apartar(t, repositorio, aplicacion.Pedido{SalidaID: salida, Tramo: limaTrujillo, Titular: "luis", Asiento: 1}, ahora); err != nil {
			t.Errorf("Apartar() del asiento liberado = %v", err)
		}
	})

	t.Run("anular otra vez falla y no repite nada", func(t *testing.T) {
		if _, err := repositorio.Anular(t.Context(), venta, "otro intento", "supervisor-2", ahora); !errors.Is(err, dominio.ErrVentaAnulada) {
			t.Errorf("Anular() otra vez = %v, quiere %v", err, dominio.ErrVentaAnulada)
		}
		const eventosDeLaVenta = "SELECT count(*) FROM eventos WHERE tipo = 'VentaAnulada' AND datos->>'ventaId' = $1"
		if n := contarDe(t, pool, "SELECT count(*) FROM anulaciones WHERE venta_id = $1", venta); n != 1 {
			t.Errorf("anulaciones = %d, quiere 1", n)
		}
		if n := contarDe(t, pool, eventosDeLaVenta, venta); n != 1 {
			t.Errorf("VentaAnulada = %d, quiere 1", n)
		}
	})

	t.Run("diez anulaciones a la vez dejan una sola", func(t *testing.T) {
		otra := conVenta(t, pool, repositorio, salida, "eva", 2, "chr_2")
		var (
			wg                  sync.WaitGroup
			mu                  sync.Mutex
			anuladas, repetidas int
		)
		for range 10 {
			wg.Go(func() {
				_, err := repositorio.Anular(t.Context(), otra, "error de venta", "supervisor-1", ahora)
				mu.Lock()
				defer mu.Unlock()
				switch {
				case err == nil:
					anuladas++
				case errors.Is(err, dominio.ErrVentaAnulada):
					repetidas++
				default:
					t.Errorf("Anular() = %v", err)
				}
			})
		}
		wg.Wait()
		if anuladas != 1 || repetidas != 9 {
			t.Errorf("anuladas = %d, repetidas = %d; quiere 1 y 9", anuladas, repetidas)
		}
		const eventosDeLaVenta = "SELECT count(*) FROM eventos WHERE tipo = 'VentaAnulada' AND datos->>'ventaId' = $1"
		if n := contarDe(t, pool, eventosDeLaVenta, otra); n != 1 {
			t.Errorf("VentaAnulada = %d, quiere 1", n)
		}
	})

	t.Run("una venta que no existe no se anula", func(t *testing.T) {
		if _, err := repositorio.Anular(t.Context(), "venta-que-no-existe", "motivo", "supervisor-1", ahora); !errors.Is(err, dominio.ErrVentaNoExiste) {
			t.Errorf("Anular() = %v, quiere %v", err, dominio.ErrVentaNoExiste)
		}
	})

	t.Run("sin responsable no se anula nada", func(t *testing.T) {
		sin := conVenta(t, pool, repositorio, salida, "leo", 3, "chr_3")
		if _, err := repositorio.Anular(t.Context(), sin, "motivo", "", ahora); err == nil {
			t.Fatal("Anular() sin responsable = nil")
		}
		for sql, quiere := range map[string]int{
			"SELECT count(*) FROM asientos_vendidos WHERE venta_id = $1":                          1,
			"SELECT count(*) FROM anulaciones WHERE venta_id = $1":                                0,
			"SELECT count(*) FROM eventos WHERE tipo = 'VentaAnulada' AND datos->>'ventaId' = $1": 0,
		} {
			if n := contarDe(t, pool, sql, sin); n != quiere {
				t.Errorf("%s = %d, quiere %d", sql, n, quiere)
			}
		}
	})

	t.Run("anotar la devolución deja el pago como devuelto, solo si la venta está anulada", func(t *testing.T) {
		if estado := estadoDelPago(t, pool, venta); estado != "aprobado" {
			t.Fatalf("pago antes de devolver = %q, quiere aprobado", estado)
		}
		if err := repositorio.Devuelta(t.Context(), venta); err != nil {
			t.Fatalf("Devuelta() = %v", err)
		}
		if estado := estadoDelPago(t, pool, venta); estado != "devuelto" {
			t.Errorf("pago después de devolver = %q, quiere devuelto", estado)
		}
		viva := conVenta(t, pool, repositorio, salida, "mia", 5, "chr_5")
		if err := repositorio.Devuelta(t.Context(), viva); err != nil {
			t.Fatalf("Devuelta() de una venta vigente = %v", err)
		}
		if estado := estadoDelPago(t, pool, viva); estado != "aprobado" {
			t.Errorf("pago de una venta vigente = %q, quiere aprobado", estado)
		}
	})
}

func TestPorAnular(t *testing.T) {
	pool, repositorio, salida := conSalida(t)
	conCaja(t, pool)
	codigoDe := func(venta string) (codigo string) {
		t.Helper()
		if err := pool.QueryRow(t.Context(), "SELECT codigo FROM ventas WHERE id = $1", venta).Scan(&codigo); err != nil {
			t.Fatalf("leer el código: %v", err)
		}
		return codigo
	}
	buscar := func(t *testing.T, venta string) dominio.VentaPorAnular {
		t.Helper()
		encontrada, err := repositorio.PorAnular(t.Context(), codigoDe(venta))
		if err != nil {
			t.Fatalf("PorAnular() = %v", err)
		}
		return encontrada
	}
	enCaja := venderPor(t, pool, repositorio, salida, 1, caja.Efectivo)
	enLinea := conVenta(t, pool, repositorio, salida, "ana", 2, "chr_1")

	t.Run("una venta de la terminal dice su viaje, su medio y dónde se vendió", func(t *testing.T) {
		quiere := dominio.VentaPorAnular{
			ID: enCaja, Codigo: codigoDe(enCaja), Origen: "Lima", Destino: "Trujillo", SaleEn: time.Date(2027, 1, 11, 1, 0, 0, 0, time.UTC),
			Asientos: []int{1}, TotalCentimos: 45_00, VendidaEn: ahora, Canal: caja.Terminal, Medio: caja.Efectivo, Terminal: "Terminal Trujillo",
		}
		if diff := cmp.Diff(quiere, buscar(t, enCaja), cmpopts.EquateApproxTime(0)); diff != "" {
			t.Errorf("PorAnular() (-quiere +obtenido):\n%s", diff)
		}
	})

	t.Run("una venta de la web no tiene terminal", func(t *testing.T) {
		if venta := buscar(t, enLinea); venta.Canal != "web" || venta.Terminal != "" || venta.Medio != caja.EnLinea || venta.Anulacion != nil {
			t.Errorf("PorAnular() = %+v", venta)
		}
	})

	t.Run("anulada dice por qué, cuándo y en qué quedó el dinero", func(t *testing.T) {
		if _, err := repositorio.Anular(t.Context(), enLinea, "no viaja", "supervisor-1", ahora); err != nil {
			t.Fatalf("Anular() = %v", err)
		}
		venta := buscar(t, enLinea)
		if venta.Anulacion == nil || venta.Anulacion.Motivo != "no viaja" || !venta.Anulacion.HechaEn.Equal(ahora) || venta.Anulacion.Devolucion != dominio.DevolucionPendiente {
			t.Fatalf("Anulacion = %+v, quiere pendiente", venta.Anulacion)
		}
		if diff := cmp.Diff([]int{2}, venta.Asientos); diff != "" {
			t.Errorf("Asientos (-quiere +obtenido):\n%s", diff)
		}
		if err := repositorio.Devuelta(t.Context(), enLinea); err != nil {
			t.Fatalf("Devuelta() = %v", err)
		}
		if devolucion := buscar(t, enLinea).Anulacion.Devolucion; devolucion != dominio.DevolucionHecha {
			t.Errorf("Devolucion = %q, quiere %q", devolucion, dominio.DevolucionHecha)
		}
	})

	t.Run("dice si el pasajero ya embarcó", func(t *testing.T) {
		if err := repositorio.Embarcar(t.Context(), salida, enCaja, 1, "agente-1", ahora); err != nil {
			t.Fatalf("Embarcar() = %v", err)
		}
		if !buscar(t, enCaja).Embarcada {
			t.Error("Embarcada = false después de escanear")
		}
	})

	t.Run("un código que no existe es un error", func(t *testing.T) {
		if _, err := repositorio.PorAnular(t.Context(), "ZZZZZZ"); !errors.Is(err, dominio.ErrVentaNoExiste) {
			t.Errorf("PorAnular() = %v, quiere %v", err, dominio.ErrVentaNoExiste)
		}
	})
}

// venderPor cobra un asiento de S/ 45 en la caja abierta de Luis y devuelve el id de la venta.
func venderPor(t *testing.T, pool *pgxpool.Pool, r *postgres.Repositorio, salida int64, asiento int, medio caja.Medio) string {
	t.Helper()
	compra := conPasajero(t, r, salida, deLuis, asiento, fmt.Sprintf("dni-%d", asiento), ahora)
	vendido, err := r.VenderEnCaja(t.Context(), compra.ID, "luis", medio, 45_00, ahora)
	if err != nil {
		t.Fatalf("VenderEnCaja() = %v", err)
	}
	var id string
	if err := pool.QueryRow(t.Context(), "SELECT id FROM ventas WHERE codigo = $1", vendido.Codigo).Scan(&id); err != nil {
		t.Fatalf("leer la venta: %v", err)
	}
	return id
}

func cerrarCaja(t *testing.T, cajas *cajapostgres.Repositorio, agente string) caja.Cierre {
	t.Helper()
	cierre, err := cajas.Cerrar(t.Context(), agente, func(c caja.Caja) (caja.Cierre, error) { return c.Cerrar(nil, ahora.Add(time.Hour)) })
	if err != nil {
		t.Fatalf("Cerrar() = %v", err)
	}
	return cierre
}

func TestAnularLoPagadoEnEfectivo(t *testing.T) {
	pool, repositorio, salida := conSalida(t)
	cajas := conCaja(t, pool)
	esperado := func(t *testing.T, agente string) int64 {
		t.Helper()
		abierta, err := cajas.Abierta(t.Context(), agente)
		if err != nil {
			t.Fatalf("Abierta(%q) = %v", agente, err)
		}
		cierre, err := abierta.Cerrar(nil, ahora)
		if err != nil {
			t.Fatalf("Cerrar() = %v", err)
		}
		return cierre.Cuentas[0].EsperadoCentimos
	}
	var terminal, otraTerminal int64
	if err := pool.QueryRow(t.Context(), "SELECT (SELECT id FROM terminales WHERE ciudad = 'Trujillo'), (SELECT id FROM terminales WHERE ciudad = 'Lima')").Scan(&terminal, &otraTerminal); err != nil {
		t.Fatalf("leer las terminales: %v", err)
	}

	t.Run("sale de la caja que vendió si sigue abierta", func(t *testing.T) {
		venta := venderPor(t, pool, repositorio, salida, 1, caja.Efectivo)
		if antes := esperado(t, "luis"); antes != 145_00 {
			t.Fatalf("efectivo esperado antes = %d, quiere 14500", antes)
		}
		anulada, err := repositorio.Anular(t.Context(), venta, "no viaja", "supervisor-1", ahora)
		if err != nil || anulada.Medio != caja.Efectivo || anulada.CargoID != "" {
			t.Fatalf("Anular() = (%+v, %v)", anulada, err)
		}
		if despues := esperado(t, "luis"); despues != 100_00 {
			t.Errorf("efectivo esperado después = %d, quiere 10000: se resta una sola vez", despues)
		}
		if estado := estadoDelPago(t, pool, venta); estado != "devuelto" {
			t.Errorf("pago = %q, quiere devuelto", estado)
		}
	})

	t.Run("lo cobrado con el POS no mueve el efectivo", func(t *testing.T) {
		venta := venderPor(t, pool, repositorio, salida, 2, caja.Tarjeta)
		if anulada, err := repositorio.Anular(t.Context(), venta, "no viaja", "supervisor-1", ahora); err != nil || anulada.Medio != caja.Tarjeta {
			t.Fatalf("Anular() = (%+v, %v)", anulada, err)
		}
		if n := contarDe(t, pool, "SELECT count(*) FROM devoluciones_en_caja WHERE venta_id = $1", venta); n != 0 {
			t.Errorf("devoluciones en caja = %d, quiere 0", n)
		}
	})

	primera := venderPor(t, pool, repositorio, salida, 3, caja.Efectivo)
	segunda := venderPor(t, pool, repositorio, salida, 4, caja.Efectivo)
	if cierre := cerrarCaja(t, cajas, "luis"); cierre.Cuentas[0].EsperadoCentimos != 190_00 {
		t.Fatalf("Cuentas = %+v, quiere S/ 190 esperados", cierre.Cuentas)
	}

	t.Run("sin una caja con ese efectivo en la terminal no se anula nada", func(t *testing.T) {
		if err := cajas.Abrir(t.Context(), "eva", otraTerminal, 500_00, ahora); err != nil {
			t.Fatalf("Abrir() = %v", err)
		}
		if err := cajas.Abrir(t.Context(), "rosa", terminal, 44_99, ahora); err != nil {
			t.Fatalf("Abrir() = %v", err)
		}
		if _, err := repositorio.Anular(t.Context(), primera, "no viaja", "supervisor-1", ahora); !errors.Is(err, dominio.ErrSinEfectivo) {
			t.Fatalf("Anular() = %v, quiere %v", err, dominio.ErrSinEfectivo)
		}
		if n := contarDe(t, pool, "SELECT count(*) FROM asientos_vendidos WHERE venta_id = $1", primera); n != 1 {
			t.Errorf("asientos vendidos = %d, quiere 1: la venta sigue igual", n)
		}
		cerrarCaja(t, cajas, "rosa")
	})

	t.Run("cerrada la que vendió, dos anulaciones a la vez no sacan más de lo que hay", func(t *testing.T) {
		if err := cajas.Abrir(t.Context(), "rosa", terminal, 50_00, ahora); err != nil {
			t.Fatalf("Abrir() = %v", err)
		}
		errores := make([]error, 2)
		var wg sync.WaitGroup
		for i, venta := range []string{primera, segunda} {
			wg.Go(func() { _, errores[i] = repositorio.Anular(t.Context(), venta, "no viaja", "supervisor-1", ahora) })
		}
		wg.Wait()
		if (errores[0] == nil) == (errores[1] == nil) || !errors.Is(errors.Join(errores...), dominio.ErrSinEfectivo) {
			t.Fatalf("Anular() a la vez = %v, quiere una anulada y la otra %v", errores, dominio.ErrSinEfectivo)
		}
		abierta, err := cajas.Abierta(t.Context(), "rosa")
		if err != nil || len(abierta.Devoluciones) != 1 || abierta.Devuelto() != 45_00 {
			t.Errorf("Abierta() = (%+v, %v), quiere una devolución de S/ 45", abierta, err)
		}
	})

	t.Run("el cierre guarda lo devuelto y no lo muestra como faltante", func(t *testing.T) {
		cierre, err := cajas.Cerrar(t.Context(), "rosa", func(c caja.Caja) (caja.Cierre, error) {
			return c.Cerrar(map[caja.Medio]int64{caja.Efectivo: 5_00}, ahora.Add(time.Hour))
		})
		if err != nil || cierre.Diferencia() != 0 {
			t.Fatalf("Cerrar() = (%+v, %v), quiere que cuadre", cierre, err)
		}
		const sql = "SELECT count(*) FROM arqueos WHERE caja_id::text = $1 AND medio = 'efectivo' AND devuelto_centimos = 4500 AND contado_centimos = 500"
		if n := contarDe(t, pool, sql, cierre.Caja.ID); n != 1 {
			t.Errorf("arqueos con lo devuelto = %d, quiere 1", n)
		}
	})
}

// Vender y anular toman las mismas cajas y los mismos asientos: si lo hicieran en otro orden, la base
// cortaría a uno de los dos.
func TestVenderYAnularALaVezNoSeTraban(t *testing.T) {
	pool, repositorio, salida := conSalida(t)
	conCaja(t, pool)
	var ventas, compras []string
	for asiento := 1; asiento <= 4; asiento++ {
		ventas = append(ventas, venderPor(t, pool, repositorio, salida, asiento, caja.Efectivo))
	}
	for asiento := 5; asiento <= 6; asiento++ {
		compras = append(compras, conPasajero(t, repositorio, salida, deLuis, asiento, fmt.Sprintf("dni-%d", asiento), ahora).ID)
	}
	var wg sync.WaitGroup
	for _, venta := range ventas {
		wg.Go(func() {
			if _, err := repositorio.Anular(t.Context(), venta, "no viaja", "supervisor-1", ahora); err != nil {
				t.Errorf("Anular() = %v", err)
			}
		})
	}
	for _, compra := range compras {
		wg.Go(func() {
			if _, err := repositorio.VenderEnCaja(t.Context(), compra, "luis", caja.Efectivo, 45_00, ahora); err != nil {
				t.Errorf("VenderEnCaja() = %v", err)
			}
		})
	}
	wg.Wait()
}

func TestDevolucionesPendientes(t *testing.T) {
	pool, repositorio, salida := conSalida(t)
	anular := func(venta string) {
		t.Helper()
		if _, err := repositorio.Anular(t.Context(), venta, "no viaja", "supervisor-1", ahora); err != nil {
			t.Fatalf("Anular() = %v", err)
		}
	}
	primera := conVenta(t, pool, repositorio, salida, "ana", 1, "chr_1")
	anular(primera)
	segunda := conVenta(t, pool, repositorio, salida, "beto", 2, "chr_2")
	anular(segunda)
	conVenta(t, pool, repositorio, salida, "caro", 3, "chr_3")
	anular(conVenta(t, pool, repositorio, salida, "dani", 4, ""))
	devuelta := conVenta(t, pool, repositorio, salida, "eli", 5, "chr_5")
	anular(devuelta)
	if err := repositorio.Devuelta(t.Context(), devuelta); err != nil {
		t.Fatalf("Devuelta() = %v", err)
	}

	pendientes, err := repositorio.DevolucionesPendientes(t.Context())
	if err != nil {
		t.Fatalf("DevolucionesPendientes() = %v", err)
	}
	quiere := []dominio.CobroPorDevolver{{VentaID: primera, CargoID: "chr_1"}, {VentaID: segunda, CargoID: "chr_2"}}
	if diff := cmp.Diff(quiere, pendientes); diff != "" {
		t.Errorf("DevolucionesPendientes() (-quiere +obtenido):\n%s", diff)
	}
}
