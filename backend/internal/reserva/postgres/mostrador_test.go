package postgres_test

import (
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	caja "github.com/andr2116d/puriy/backend/internal/caja/dominio"
	cajapostgres "github.com/andr2116d/puriy/backend/internal/caja/postgres"
	"github.com/andr2116d/puriy/backend/internal/reserva/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
	"github.com/andr2116d/puriy/backend/internal/reserva/postgres"
)

var _ aplicacion.VentasDeAgente = (*postgres.Repositorio)(nil)

const (
	deLuis = "cuenta:luis"
	deAna  = "navegador:el-secreto-que-solo-conoce-ana"
)

// conCaja abre la caja de Luis en la terminal de Trujillo con S/ 100.
func conCaja(t *testing.T, pool *pgxpool.Pool) *cajapostgres.Repositorio {
	t.Helper()
	cajas := cajapostgres.NuevoRepositorio(pool)
	var terminal int64
	if err := pool.QueryRow(t.Context(), "SELECT id FROM terminales WHERE ciudad = 'Trujillo'").Scan(&terminal); err != nil {
		t.Fatalf("leer la terminal: %v", err)
	}
	if err := cajas.Abrir(t.Context(), "luis", terminal, 100_00, ahora); err != nil {
		t.Fatalf("Abrir() = %v", err)
	}
	return cajas
}

func TestVenderEnCaja(t *testing.T) {
	pool, repositorio, salida := conSalida(t)
	compra := conPasajero(t, repositorio, salida, deLuis, 1, "dni-1", ahora)

	t.Run("sin caja abierta no se vende", func(t *testing.T) {
		if _, err := repositorio.VenderEnCaja(t.Context(), compra.ID, "luis", caja.Efectivo, 45_00, ahora); !errors.Is(err, caja.ErrSinCaja) {
			t.Errorf("VenderEnCaja() = %v, quiere %v", err, caja.ErrSinCaja)
		}
	})
	conCaja(t, pool)

	t.Run("el monto tiene que ser el total", func(t *testing.T) {
		if _, err := repositorio.VenderEnCaja(t.Context(), compra.ID, "luis", caja.Efectivo, 44_00, ahora); !errors.Is(err, dominio.ErrMontoDistinto) {
			t.Errorf("VenderEnCaja() = %v, quiere %v", err, dominio.ErrMontoDistinto)
		}
	})

	t.Run("el agente no cobra la compra de otra persona", func(t *testing.T) {
		ajena := conPasajero(t, repositorio, salida, "cuenta:rosa", 6, "dni-6", ahora)
		if _, err := repositorio.VenderEnCaja(t.Context(), ajena.ID, "luis", caja.Efectivo, 45_00, ahora); !errors.Is(err, dominio.ErrCompraNoExiste) {
			t.Errorf("VenderEnCaja() = %v, quiere %v", err, dominio.ErrCompraNoExiste)
		}
		if err := repositorio.Soltar(t.Context(), ajena.ID, "cuenta:rosa", 6); err != nil {
			t.Fatalf("Soltar() = %v", err)
		}
	})

	t.Run("dos envíos a la vez hacen una sola venta", func(t *testing.T) {
		codigos := make([]string, 4)
		var wg sync.WaitGroup
		for i := range codigos {
			wg.Go(func() {
				pago, err := repositorio.VenderEnCaja(t.Context(), compra.ID, "luis", caja.Tarjeta, 45_00, ahora)
				if err != nil || pago.Estado != dominio.Aprobado {
					t.Errorf("VenderEnCaja() = (%+v, %v)", pago, err)
				}
				codigos[i] = pago.Codigo
			})
		}
		wg.Wait()
		for _, codigo := range codigos {
			if codigo == "" || codigo != codigos[0] {
				t.Errorf("códigos = %v, quiere el mismo", codigos)
			}
		}
	})

	t.Run("la venta dice el agente, la terminal Trujillo y el canal, y avisa como las demás", func(t *testing.T) {
		for sql, quiere := range map[string]int{
			`SELECT count(*) FROM ventas v JOIN cajas c ON c.id = v.caja_id JOIN terminales t ON t.id = c.terminal_id
				WHERE v.canal = 'terminal' AND c.agente = 'luis' AND t.ciudad = 'Trujillo'`: 1,
			"SELECT count(*) FROM ventas": 1,
			"SELECT count(*) FROM pagos WHERE medio = 'tarjeta' AND estado = 'aprobado' AND cargo_id = ''": 1,
			"SELECT count(*) FROM eventos WHERE tipo = 'VentaConfirmada'":                                  1,
			"SELECT count(*) FROM ventas WHERE titular = 'mostrador:luis'":                                 1,
			"SELECT count(*) FROM compras":                                                                 0,
		} {
			if n := contar(t, pool, sql); n != quiere {
				t.Errorf("%s = %d, quiere %d", sql, n, quiere)
			}
		}
	})

	t.Run("sin datos de pasajeros o vencida no se vende", func(t *testing.T) {
		sin, err := apartar(t, repositorio, aplicacion.Pedido{SalidaID: salida, Tramo: limaTrujillo, Titular: deLuis, Asiento: 2}, ahora)
		if err != nil {
			t.Fatalf("Apartar() = %v", err)
		}
		if _, err := repositorio.VenderEnCaja(t.Context(), sin.ID, "luis", caja.Yape, 45_00, ahora); !errors.Is(err, dominio.ErrFaltanDatos) {
			t.Errorf("VenderEnCaja() sin datos = %v, quiere %v", err, dominio.ErrFaltanDatos)
		}
		if _, err := repositorio.VenderEnCaja(t.Context(), sin.ID, "luis", caja.Yape, 45_00, ahora.Add(11*time.Minute)); !errors.Is(err, dominio.ErrCompraVencida) {
			t.Errorf("VenderEnCaja() vencida = %v, quiere %v", err, dominio.ErrCompraVencida)
		}
	})
}

// La web y la terminal piden el mismo asiento a la vez: lo aparta uno solo, venga de donde venga.
func TestElMismoAsientoDesdeLaWebYLaTerminal(t *testing.T) {
	_, repositorio, salida := conSalida(t)
	errores := make([]error, 2)
	var wg sync.WaitGroup
	for i, titular := range []string{"navegador:ana", deLuis} {
		wg.Go(func() {
			_, errores[i] = apartar(t, repositorio, aplicacion.Pedido{SalidaID: salida, Tramo: limaTrujillo, Titular: titular, Asiento: 5}, ahora)
		})
	}
	wg.Wait()

	if (errores[0] == nil) == (errores[1] == nil) {
		t.Fatalf("Apartar() a la vez = %v, quiere que gane uno solo", errores)
	}
	if err := errors.Join(errores...); !errors.Is(err, dominio.ErrAsientoOcupado) {
		t.Errorf("el que pierde = %v, quiere %v", err, dominio.ErrAsientoOcupado)
	}
}

func TestCerrarUnaCajaConVentas(t *testing.T) {
	pool, repositorio, salida := conSalida(t)
	cajas := conCaja(t, pool)
	if _, err := pool.Exec(t.Context(), "UPDATE tarifas SET precio_centimos = 15000"); err != nil {
		t.Fatalf("cambiar la tarifa: %v", err)
	}
	for i, medio := range []caja.Medio{caja.Efectivo, caja.Efectivo, caja.Tarjeta} {
		compra := conPasajero(t, repositorio, salida, deLuis, i+1, "dni-"+string(rune('1'+i)), ahora)
		if _, err := repositorio.VenderEnCaja(t.Context(), compra.ID, "luis", medio, 150_00, ahora); err != nil {
			t.Fatalf("VenderEnCaja() = %v", err)
		}
	}

	cierre, err := cajas.Cerrar(t.Context(), "luis", func(c caja.Caja) (caja.Cierre, error) {
		return c.Cerrar(map[caja.Medio]int64{caja.Efectivo: 400_00, caja.Tarjeta: 150_00}, ahora.Add(8*time.Hour))
	})

	if err != nil || cierre.Diferencia() != 0 {
		t.Fatalf("Cerrar() = (%+v, %v), quiere diferencia 0", cierre, err)
	}
	if cierre.Cuentas[0].VendidoCentimos != 300_00 || cierre.Cuentas[1].VendidoCentimos != 150_00 {
		t.Errorf("Cuentas = %+v, quiere S/ 300 en efectivo y S/ 150 con tarjeta", cierre.Cuentas)
	}
	compra := conPasajero(t, repositorio, salida, deLuis, 4, "dni-4", ahora)
	if _, err := repositorio.VenderEnCaja(t.Context(), compra.ID, "luis", caja.Efectivo, 150_00, ahora); !errors.Is(err, caja.ErrSinCaja) {
		t.Errorf("VenderEnCaja() con la caja cerrada = %v, quiere %v", err, caja.ErrSinCaja)
	}
}

func TestEnlazar(t *testing.T) {
	pool, repositorio, salida := conSalida(t)
	secreto := strings.TrimPrefix(deAna, "navegador:")
	compra := conPasajero(t, repositorio, salida, deLuis, 1, "dni-1", ahora)
	if _, err := repositorio.Enlazar(t.Context(), compra.ID, "luis", secreto, ahora); !errors.Is(err, caja.ErrSinCaja) {
		t.Fatalf("Enlazar() sin caja = %v, quiere %v", err, caja.ErrSinCaja)
	}
	cajas := conCaja(t, pool)
	ultimoEnlace := func(en time.Time) caja.EstadoDeEnlace {
		t.Helper()
		abierta, err := cajas.Abierta(t.Context(), "luis")
		if err != nil || len(abierta.Enlaces) == 0 {
			t.Fatalf("Abierta() = (%+v, %v)", abierta, err)
		}
		return abierta.Enlaces[0].Estado(en)
	}
	// El enlace se manda cuando ya pasaron 9 de los 10 minutos del apartado.
	enviado := ahora.Add(9 * time.Minute)

	enlazada, err := repositorio.Enlazar(t.Context(), compra.ID, "luis", secreto, enviado)

	if err != nil || enlazada.MontoCentimos != 45_00 || enlazada.Origen != "Lima" || enlazada.Destino != "Trujillo" || string(enlazada.Contacto) != "contacto cifrado" {
		t.Fatalf("Enlazar() = (%+v, %v)", enlazada, err)
	}
	t.Run("los asientos siguen apartados 15 minutos desde que se manda", func(t *testing.T) {
		if estado := estadoDe(t, repositorio, salida, limaTrujillo, "", 1, enviado.Add(14*time.Minute)); estado == dominio.Libre {
			t.Errorf("asiento a los 14 minutos = %v, quiere apartado", estado)
		}
		if estado := ultimoEnlace(enviado.Add(14 * time.Minute)); estado != caja.Pendiente {
			t.Errorf("enlace a los 14 minutos = %q, quiere pendiente", estado)
		}
	})

	t.Run("solo quien tiene el enlace ve la compra", func(t *testing.T) {
		if _, err := repositorio.Resumen(t.Context(), compra.ID, deLuis, enviado); !errors.Is(err, dominio.ErrCompraNoExiste) {
			t.Errorf("Resumen() del agente = %v, quiere %v", err, dominio.ErrCompraNoExiste)
		}
		if pago, err := repositorio.Resumen(t.Context(), compra.ID, deAna, enviado); err != nil || pago.MontoCentimos != 45_00 {
			t.Errorf("Resumen() del cliente = (%+v, %v)", pago, err)
		}
	})

	t.Run("sin pagar, a los 16 minutos los asientos quedan libres", func(t *testing.T) {
		tarde := enviado.Add(16 * time.Minute)
		if estado := estadoDe(t, repositorio, salida, limaTrujillo, "", 1, tarde); estado != dominio.Libre {
			t.Errorf("asiento a los 16 minutos = %v, quiere libre", estado)
		}
		if _, _, err := repositorio.Iniciar(t.Context(), compra.ID, deAna, tarde); !errors.Is(err, dominio.ErrCompraVencida) {
			t.Errorf("Iniciar() = %v, quiere %v", err, dominio.ErrCompraVencida)
		}
		if n, err := repositorio.LiberarVencidos(t.Context(), tarde); err != nil || n != 1 {
			t.Errorf("LiberarVencidos() = (%d, %v), quiere 1", n, err)
		}
		if estado := ultimoEnlace(tarde); estado != caja.Vencido {
			t.Errorf("enlace = %q, quiere vencido", estado)
		}
	})

	t.Run("la venta pagada con el enlace es de la caja del agente, por teléfono", func(t *testing.T) {
		otra := conPasajero(t, repositorio, salida, deLuis, 2, "dni-2", enviado)
		// Se enlaza un segundo después, para que sea el primero de la lista.
		if _, err := repositorio.Enlazar(t.Context(), otra.ID, "luis", secreto, enviado.Add(time.Second)); err != nil {
			t.Fatalf("Enlazar() = %v", err)
		}
		pago, _, err := repositorio.Iniciar(t.Context(), otra.ID, deAna, enviado)
		if err != nil {
			t.Fatalf("Iniciar() = %v", err)
		}
		if estado := ultimoEnlace(enviado); estado != caja.EnRevision {
			t.Errorf("enlace con el cobro en marcha = %q, quiere en revisión", estado)
		}
		if _, err := repositorio.Confirmar(t.Context(), pago, "chr_1", enviado); err != nil {
			t.Fatalf("Confirmar() = %v", err)
		}
		if n := contar(t, pool, "SELECT count(*) FROM ventas v JOIN cajas c ON c.id = v.caja_id WHERE v.canal = 'telefono' AND c.agente = 'luis'"); n != 1 {
			t.Errorf("ventas por teléfono de Luis = %d, quiere 1", n)
		}
		abierta, err := cajas.Abierta(t.Context(), "luis")
		if err != nil || abierta.Vendido(caja.EnLinea) != 45_00 || abierta.Enlaces[0].Estado(enviado) != caja.Pagado {
			t.Errorf("caja = (%+v, %v), quiere el enlace pagado", abierta, err)
		}
	})
}
