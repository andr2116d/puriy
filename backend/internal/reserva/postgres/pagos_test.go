package postgres_test

import (
	"errors"
	"regexp"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/andr2116d/puriy/backend/internal/reserva/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
	"github.com/andr2116d/puriy/backend/internal/reserva/postgres"
)

var (
	_ aplicacion.Cobros           = (*postgres.Repositorio)(nil)
	_ aplicacion.PagosSinResolver = (*postgres.Repositorio)(nil)
)

// conPasajero deja una compra con un asiento apartado y sus datos guardados.
func conPasajero(t *testing.T, r *postgres.Repositorio, salida int64, titular string, asiento int, huella string, en time.Time) dominio.Compra {
	t.Helper()
	compra, err := apartar(t, r, aplicacion.Pedido{SalidaID: salida, Tramo: limaTrujillo, Titular: titular, Asiento: asiento}, en)
	if err != nil {
		t.Fatalf("Apartar() = %v", err)
	}
	datos := aplicacion.ViajerosProtegidos{
		Pasajeros:    []aplicacion.PasajeroProtegido{{Asiento: asiento, Huella: []byte(huella), Datos: []byte("cifrado")}},
		Contacto:     []byte("contacto cifrado"),
		HuellaCorreo: []byte("correo-" + titular), HuellaDocumento: []byte("documento-" + titular),
	}
	if err := r.GuardarViajeros(t.Context(), compra, datos, en); err != nil {
		t.Fatalf("GuardarViajeros() = %v", err)
	}
	return compra
}

func contar(t *testing.T, pool *pgxpool.Pool, sql string) (n int) {
	t.Helper()
	if err := pool.QueryRow(t.Context(), sql).Scan(&n); err != nil {
		t.Fatalf("QueryRow(%q) = %v", sql, err)
	}
	return n
}

func TestIniciarPago(t *testing.T) {
	pool, repositorio, salida := conSalida(t)
	compra := conPasajero(t, repositorio, salida, "ana", 1, "dni-1", ahora)

	t.Run("sin datos de pasajeros no se cobra", func(t *testing.T) {
		sin, err := apartar(t, repositorio, aplicacion.Pedido{SalidaID: salida, Tramo: limaTrujillo, Titular: "luis", Asiento: 2}, ahora)
		if err != nil {
			t.Fatalf("Apartar() = %v", err)
		}
		if _, _, err := repositorio.Iniciar(t.Context(), sin.ID, "luis", ahora); !errors.Is(err, dominio.ErrFaltanDatos) {
			t.Errorf("Iniciar() sin datos = %v, quiere %v", err, dominio.ErrFaltanDatos)
		}
	})

	t.Run("no se cobra una compra vencida ni ajena", func(t *testing.T) {
		if _, _, err := repositorio.Iniciar(t.Context(), compra.ID, "ana", ahora.Add(11*time.Minute)); !errors.Is(err, dominio.ErrCompraVencida) {
			t.Errorf("Iniciar() vencida = %v, quiere %v", err, dominio.ErrCompraVencida)
		}
		if _, _, err := repositorio.Iniciar(t.Context(), compra.ID, "eva", ahora); !errors.Is(err, dominio.ErrCompraNoExiste) {
			t.Errorf("Iniciar() ajena = %v, quiere %v", err, dominio.ErrCompraNoExiste)
		}
	})

	t.Run("dos pedidos a la vez anotan un solo cobro", func(t *testing.T) {
		var (
			wg     sync.WaitGroup
			mu     sync.Mutex
			nuevos int
		)
		for range 10 {
			wg.Go(func() {
				pago, nuevo, err := repositorio.Iniciar(t.Context(), compra.ID, "ana", ahora)
				mu.Lock()
				defer mu.Unlock()
				if err != nil || pago.MontoCentimos != 4500 {
					t.Errorf("Iniciar() = (%+v, %v)", pago, err)
				}
				if nuevo {
					nuevos++
				}
			})
		}
		wg.Wait()
		if nuevos != 1 {
			t.Errorf("cobros nuevos = %d, quiere 1", nuevos)
		}
	})

	t.Run("con un cobro en marcha no se tocan los asientos", func(t *testing.T) {
		if err := repositorio.Soltar(t.Context(), compra.ID, "ana", 1); !errors.Is(err, dominio.ErrPagoEnCurso) {
			t.Errorf("Soltar() = %v, quiere %v", err, dominio.ErrPagoEnCurso)
		}
		if n := contar(t, pool, "SELECT count(*) FROM apartados WHERE asiento = 1"); n != 1 {
			t.Errorf("apartados del asiento 1 = %d, quiere 1", n)
		}
	})
}

func TestConfirmarVenta(t *testing.T) {
	pool, repositorio, salida := conSalida(t)
	iniciar := func(compra dominio.Compra) dominio.Pago {
		t.Helper()
		pago, _, err := repositorio.Iniciar(t.Context(), compra.ID, compra.Titular, ahora)
		if err != nil {
			t.Fatalf("Iniciar() = %v", err)
		}
		return pago
	}
	compra := conPasajero(t, repositorio, salida, "ana", 1, "dni-1", ahora)

	vendido, err := repositorio.Confirmar(t.Context(), iniciar(compra), "chr_1", ahora)
	if err != nil {
		t.Fatalf("Confirmar() = %v", err)
	}

	t.Run("vende, guarda la venta y el evento, y borra los apartados", func(t *testing.T) {
		if vendido.Estado != dominio.Aprobado || !regexp.MustCompile(`^[A-Z0-9]{6}$`).MatchString(vendido.Codigo) {
			t.Errorf("Confirmar() = %q %q", vendido.Estado, vendido.Codigo)
		}
		for sql, quiere := range map[string]int{
			"SELECT count(*) FROM asientos_vendidos WHERE venta_id IS NOT NULL AND precio_centimos = 4500 AND huella IS NOT NULL": 1,
			"SELECT count(*) FROM ventas":    1,
			"SELECT count(*) FROM apartados": 0,
			"SELECT count(*) FROM eventos WHERE tipo = 'VentaConfirmada' AND datos->>'codigo' IS NOT NULL": 1,
			"SELECT count(*) FROM eventos WHERE tipo = 'AsientoVendido'":                                   1,
		} {
			if n := contar(t, pool, sql); n != quiere {
				t.Errorf("%s = %d, quiere %d", sql, n, quiere)
			}
		}
	})

	t.Run("la venta guarda las huellas del contacto de quien compró", func(t *testing.T) {
		sql := "SELECT count(*) FROM ventas WHERE huella_correo = convert_to('correo-ana', 'UTF8') AND huella_documento = convert_to('documento-ana', 'UTF8')"
		if n := contar(t, pool, sql); n != 1 {
			t.Errorf("%s = %d, quiere 1", sql, n)
		}
	})

	t.Run("quien compró vuelve a ver su código", func(t *testing.T) {
		pago, nuevo, err := repositorio.Iniciar(t.Context(), compra.ID, "ana", ahora)
		if err != nil || nuevo || pago.Codigo != vendido.Codigo {
			t.Errorf("Iniciar() otra vez = (%q, %v, %v), quiere el mismo código", pago.Codigo, nuevo, err)
		}
	})

	t.Run("el documento ya vendido no viaja otra vez en ese tramo", func(t *testing.T) {
		otra, err := apartar(t, repositorio, aplicacion.Pedido{SalidaID: salida, Tramo: limaTrujillo, Titular: "eva", Asiento: 2}, ahora)
		if err != nil {
			t.Fatalf("Apartar() = %v", err)
		}
		err = repositorio.GuardarViajeros(t.Context(), otra, aplicacion.ViajerosProtegidos{
			Pasajeros: []aplicacion.PasajeroProtegido{{Asiento: 2, Huella: []byte("dni-1"), Datos: []byte("x")}}, Contacto: []byte("x"),
		}, ahora)
		if !errors.Is(err, dominio.ErrDocumentoRepetido) {
			t.Errorf("GuardarViajeros() = %v, quiere %v", err, dominio.ErrDocumentoRepetido)
		}
	})

	t.Run("si el asiento ya es de otro no vende nada y pide devolver", func(t *testing.T) {
		tarde := conPasajero(t, repositorio, salida, "sol", 3, "dni-3", ahora)
		pago := iniciar(tarde)
		despues := ahora.Add(11 * time.Minute)
		conPasajero(t, repositorio, salida, "ian", 3, "dni-4", despues)

		if _, err := repositorio.Confirmar(t.Context(), pago, "chr_2", despues); !errors.Is(err, dominio.ErrAsientoPerdido) {
			t.Errorf("Confirmar() = %v, quiere %v", err, dominio.ErrAsientoPerdido)
		}
		if err := repositorio.Devolver(t.Context(), pago, "chr_2"); err != nil {
			t.Fatalf("Devolver() = %v", err)
		}
		if n := contar(t, pool, "SELECT count(*) FROM ventas"); n != 1 {
			t.Errorf("ventas = %d, quiere 1", n)
		}
		resumen, err := repositorio.Resumen(t.Context(), tarde.ID, "sol", despues)
		if err != nil || resumen.Estado != dominio.Devuelto {
			t.Errorf("Resumen() = (%q, %v), quiere devuelto", resumen.Estado, err)
		}
	})

	t.Run("si falla guardar la venta no queda nada a medias", func(t *testing.T) {
		otra := conPasajero(t, repositorio, salida, "leo", 5, "dni-5", ahora)
		pago := iniciar(otra)
		// Un precio imposible hace fallar la base cuando la venta ya se guardó.
		pago.Asientos[0].PrecioCentimos = -1

		if _, err := repositorio.Confirmar(t.Context(), pago, "chr_3", ahora); err == nil {
			t.Fatal("Confirmar() con un asiento que la base rechaza = nil")
		}
		for sql, quiere := range map[string]int{
			"SELECT count(*) FROM ventas":                              1,
			"SELECT count(*) FROM asientos_vendidos WHERE asiento = 5": 0,
			"SELECT count(*) FROM apartados WHERE asiento = 5":         1,
			"SELECT count(*) FROM pagos WHERE estado = 'aprobado'":     1,
		} {
			if n := contar(t, pool, sql); n != quiere {
				t.Errorf("%s = %d, quiere %d", sql, n, quiere)
			}
		}
	})

	t.Run("en revisión los asientos no se liberan solos", func(t *testing.T) {
		lenta := conPasajero(t, repositorio, salida, "mia", 6, "dni-6", ahora)
		if err := repositorio.Revisar(t.Context(), iniciar(lenta), "", ahora); err != nil {
			t.Fatalf("Revisar() = %v", err)
		}
		despues := ahora.Add(24 * time.Hour)
		if _, err := repositorio.LiberarVencidos(t.Context(), despues); err != nil {
			t.Fatalf("LiberarVencidos() = %v", err)
		}
		if n := contar(t, pool, "SELECT count(*) FROM apartados WHERE asiento = 6"); n != 1 {
			t.Errorf("apartados del asiento en revisión = %d, quiere 1", n)
		}
		resumen, err := repositorio.Resumen(t.Context(), lenta.ID, "mia", despues)
		if err != nil || resumen.Estado != dominio.EnRevision {
			t.Errorf("Resumen() = (%q, %v), quiere en revisión", resumen.Estado, err)
		}
	})

	t.Run("un cobro que empieza a segundos de vencer no pierde sus asientos", func(t *testing.T) {
		cobrandose := conPasajero(t, repositorio, salida, "eva", 7, "dni-7", ahora)
		if _, _, err := repositorio.Iniciar(t.Context(), cobrandose.ID, "eva", cobrandose.VenceEn.Add(-5*time.Second)); err != nil {
			t.Fatalf("Iniciar() = %v", err)
		}

		if _, err := repositorio.LiberarVencidos(t.Context(), cobrandose.VenceEn.Add(5*time.Second)); err != nil {
			t.Fatalf("LiberarVencidos() = %v", err)
		}

		if n := contar(t, pool, "SELECT count(*) FROM apartados WHERE asiento = 7"); n != 1 {
			t.Errorf("apartados del asiento que se cobra = %d, quiere 1: soltarlo deja que otra persona lo tome y obliga a devolver el cobro", n)
		}
	})
}

// enRevision deja un pago en revisión, como cuando la pasarela no respondió a tiempo.
func enRevision(t *testing.T, r *postgres.Repositorio, salida int64, titular string, asiento int, en time.Time) dominio.Pago {
	t.Helper()
	compra := conPasajero(t, r, salida, titular, asiento, "dni-"+titular, en)
	pago, _, err := r.Iniciar(t.Context(), compra.ID, titular, en)
	if err != nil {
		t.Fatalf("Iniciar() = %v", err)
	}
	if err := r.Revisar(t.Context(), pago, "", en); err != nil {
		t.Fatalf("Revisar() = %v", err)
	}
	pago.Estado = dominio.EnRevision
	return pago
}

func TestLeerPagosSinResolver(t *testing.T) {
	_, repositorio, salida := conSalida(t)
	pago := enRevision(t, repositorio, salida, "ana", 1, ahora)

	t.Run("lee el pago con lo que se cobra", func(t *testing.T) {
		leido, err := repositorio.Pago(t.Context(), pago.ID)
		if err != nil {
			t.Fatalf("Pago() = %v", err)
		}
		if leido.Estado != dominio.EnRevision || leido.CompraID != pago.CompraID || leido.MontoCentimos != pago.MontoCentimos || len(leido.Asientos) != 1 {
			t.Errorf("Pago() = %+v, quiere el pago en revisión con su compra, su monto y su asiento", leido)
		}
	})

	for _, id := range []string{"no-es-un-uuid", "00000000-0000-0000-0000-000000000000"} {
		t.Run("un pago que no existe: "+id, func(t *testing.T) {
			if _, err := repositorio.Pago(t.Context(), id); !errors.Is(err, dominio.ErrPagoNoExiste) {
				t.Errorf("Pago(%q) = %v, quiere %v", id, err, dominio.ErrPagoNoExiste)
			}
		})
	}

	t.Run("los sin resolver salen solo si empezaron hasta ese momento", func(t *testing.T) {
		antes, err := repositorio.SinResolver(t.Context(), ahora.Add(-time.Minute))
		if err != nil || len(antes) != 0 {
			t.Errorf("SinResolver(antes del pago) = %v, %v; quiere ninguno", antes, err)
		}
		despues, err := repositorio.SinResolver(t.Context(), ahora.Add(time.Minute))
		if err != nil || len(despues) != 1 || despues[0].ID != pago.ID {
			t.Errorf("SinResolver(después del pago) = %v, %v; quiere el pago en revisión", despues, err)
		}
	})
}

func TestCancelarUnPagoSinResolver(t *testing.T) {
	pool, repositorio, salida := conSalida(t)

	t.Run("rechazado libera los asientos y borra la compra", func(t *testing.T) {
		pago := enRevision(t, repositorio, salida, "ana", 1, ahora)

		if err := repositorio.Cancelar(t.Context(), pago, dominio.Rechazado, "Fondos insuficientes", "chr_1"); err != nil {
			t.Fatalf("Cancelar() = %v", err)
		}
		for sql, quiere := range map[string]int{
			"SELECT count(*) FROM pagos WHERE estado = 'rechazado' AND motivo = 'Fondos insuficientes'": 1,
			"SELECT count(*) FROM apartados WHERE asiento = 1":                                          0,
			"SELECT count(*) FROM compras WHERE titular = 'ana'":                                        0,
			"SELECT count(*) FROM eventos WHERE tipo = 'AsientoLiberado'":                               1,
		} {
			if n := contar(t, pool, sql); n != quiere {
				t.Errorf("%s = %d, quiere %d", sql, n, quiere)
			}
		}
	})

	t.Run("devuelto avisa la devolución para que llegue el correo", func(t *testing.T) {
		pago := enRevision(t, repositorio, salida, "leo", 2, ahora)

		if err := repositorio.Cancelar(t.Context(), pago, dominio.Devuelto, "Los asientos ya no estaban apartados", "chr_2"); err != nil {
			t.Fatalf("Cancelar() = %v", err)
		}
		if n := contar(t, pool, "SELECT count(*) FROM eventos WHERE tipo = 'PagoDevuelto' AND tema = 'ventas'"); n != 1 {
			t.Errorf("eventos PagoDevuelto = %d, quiere 1", n)
		}
	})

	t.Run("un pago ya resuelto no cambia", func(t *testing.T) {
		pago := enRevision(t, repositorio, salida, "eva", 3, ahora)
		if err := repositorio.Cancelar(t.Context(), pago, dominio.Rechazado, "", ""); err != nil {
			t.Fatalf("Cancelar() = %v", err)
		}

		if err := repositorio.Cancelar(t.Context(), pago, dominio.Devuelto, "", ""); !errors.Is(err, dominio.ErrPagoResuelto) {
			t.Errorf("Cancelar() otra vez = %v, quiere %v", err, dominio.ErrPagoResuelto)
		}
		if _, err := repositorio.Confirmar(t.Context(), pago, "chr_3", ahora); !errors.Is(err, dominio.ErrPagoResuelto) {
			t.Errorf("Confirmar() de un pago rechazado = %v, quiere %v", err, dominio.ErrPagoResuelto)
		}
	})
}

func TestConfirmarUnPagoEnRevision(t *testing.T) {
	pool, repositorio, salida := conSalida(t)
	pago := enRevision(t, repositorio, salida, "ana", 1, ahora)
	despues := ahora.Add(5 * time.Minute)

	if _, err := repositorio.Confirmar(t.Context(), pago, "chr_1", despues); err != nil {
		t.Fatalf("Confirmar() = %v", err)
	}
	if _, err := repositorio.Confirmar(t.Context(), pago, "chr_1", despues); !errors.Is(err, dominio.ErrPagoResuelto) {
		t.Errorf("Confirmar() otra vez = %v, quiere %v: un aviso repetido no vende dos veces", err, dominio.ErrPagoResuelto)
	}
	if n := contar(t, pool, "SELECT count(*) FROM ventas"); n != 1 {
		t.Errorf("ventas = %d, quiere 1", n)
	}
}
