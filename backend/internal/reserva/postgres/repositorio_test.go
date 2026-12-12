package postgres_test

import (
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/andr2116d/puriy/backend/internal/basedatos/basedatosprueba"
	programacion "github.com/andr2116d/puriy/backend/internal/programacion/dominio"
	"github.com/andr2116d/puriy/backend/internal/reserva/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
	"github.com/andr2116d/puriy/backend/internal/reserva/postgres"
)

var (
	_ aplicacion.Reservas = (*postgres.Repositorio)(nil)

	ahora         = time.Date(2027, 1, 9, 12, 0, 0, 0, time.UTC)
	limaTrujillo  = programacion.Tramo{Origen: 1, Destino: 2}
	trujilloPiura = programacion.Tramo{Origen: 2, Destino: 4}
	limaChiclayo  = programacion.Tramo{Origen: 1, Destino: 3}
)

// conSalida deja una salida Lima, Trujillo, Chiclayo, Piura con un bus de ocho asientos en un piso.
func conSalida(t *testing.T) (*pgxpool.Pool, *postgres.Repositorio, int64) {
	t.Helper()
	pool := basedatosprueba.Migrada(t).API
	id := func(sql string, argumentos ...any) (id int64) {
		t.Helper()
		if err := pool.QueryRow(t.Context(), sql, argumentos...).Scan(&id); err != nil {
			t.Fatalf("QueryRow(%q) = %v", sql, err)
		}
		return id
	}
	ejecutar := func(sql string, argumentos ...any) {
		t.Helper()
		if _, err := pool.Exec(t.Context(), sql, argumentos...); err != nil {
			t.Fatalf("Exec(%q) = %v", sql, err)
		}
	}
	ruta := id("INSERT INTO rutas (nombre) VALUES ('Lima - Piura') RETURNING id")
	for i, ciudad := range []string{"Lima", "Trujillo", "Chiclayo", "Piura"} {
		terminal := id("INSERT INTO terminales (nombre, ciudad) VALUES ('Terminal ' || $1::text, $1) RETURNING id", ciudad)
		ejecutar("INSERT INTO paradas (ruta_id, orden, terminal_id, minutos_desde_anterior) VALUES ($1, $2, $3, $4)", ruta, i+1, terminal, min(i, 1)*180)
	}
	bus := id("INSERT INTO buses (placa) VALUES ('ABC-123') RETURNING id")
	ejecutar("INSERT INTO pisos (bus_id, numero, tipo_asiento) VALUES ($1, 1, 'Cama 160°')", bus)
	ejecutar("INSERT INTO asientos (bus_id, numero, piso, fila, columna) SELECT $1, n, 1, (n + 1) / 2, 1 + (n + 1) % 2 FROM generate_series(1, 8) n", bus)
	salida := id("INSERT INTO salidas (ruta_id, bus_id, sale_en, llega_en) VALUES ($1, $2, '2027-01-10 20:00-05', '2027-01-11 12:00-05') RETURNING id", ruta, bus)
	for _, tramo := range []programacion.Tramo{limaTrujillo, trujilloPiura, limaChiclayo} {
		ejecutar("INSERT INTO tarifas (salida_id, origen, destino, tipo_asiento, precio_centimos) VALUES ($1, $2, $3, 'Cama 160°', 4500)", salida, tramo.Origen, tramo.Destino)
	}
	return pool, postgres.NuevoRepositorio(pool), salida
}

func apartar(t *testing.T, r *postgres.Repositorio, pedido aplicacion.Pedido, en time.Time) (dominio.Compra, error) {
	t.Helper()
	return r.Apartar(t.Context(), pedido, dominio.AsientoDelBus{Numero: pedido.Asiento}, en)
}

func estadoDe(t *testing.T, r *postgres.Repositorio, salida int64, tramo programacion.Tramo, compraID string, asiento int, en time.Time) dominio.Estado {
	t.Helper()
	mapa, err := r.Mapa(t.Context(), salida, tramo, compraID, en)
	if err != nil {
		t.Fatalf("Mapa() = %v", err)
	}
	return mapa.Asientos[asiento-1].Estado
}

func TestApartarALaVez(t *testing.T) {
	_, repositorio, salida := conSalida(t)
	var (
		wg             sync.WaitGroup
		mu             sync.Mutex
		ganan, pierden int
	)
	for i := range 50 {
		wg.Go(func() {
			_, err := apartar(t, repositorio, aplicacion.Pedido{SalidaID: salida, Tramo: limaTrujillo, Titular: string(rune('A' + i)), Asiento: 3}, ahora)
			mu.Lock()
			defer mu.Unlock()
			switch {
			case err == nil:
				ganan++
			case errors.Is(err, dominio.ErrAsientoOcupado):
				pierden++
			default:
				t.Errorf("Apartar() a la vez = %v", err)
			}
		})
	}
	wg.Wait()

	if ganan != 1 || pierden != 49 {
		t.Errorf("de 50 pedidos del mismo asiento ganan %d y pierden %d, quiere 1 y 49", ganan, pierden)
	}
}

func TestApartar(t *testing.T) {
	pool, repositorio, salida := conSalida(t)
	pedido := func(titular string, tramo programacion.Tramo, asiento int) aplicacion.Pedido {
		return aplicacion.Pedido{SalidaID: salida, Tramo: tramo, Titular: titular, Asiento: asiento}
	}
	if _, err := pool.Exec(t.Context(), "INSERT INTO asientos_vendidos (salida_id, asiento, origen, destino) VALUES ($1, 8, 1, 2)", salida); err != nil {
		t.Fatalf("vender el asiento 8: %v", err)
	}

	t.Run("un asiento vendido sigue libre en un tramo que no se cruza", func(t *testing.T) {
		if _, err := apartar(t, repositorio, pedido("ana", limaChiclayo, 8), ahora); !errors.Is(err, dominio.ErrAsientoOcupado) {
			t.Errorf("Apartar(Lima-Chiclayo) = %v, quiere %v", err, dominio.ErrAsientoOcupado)
		}
		if _, err := apartar(t, repositorio, pedido("ana", trujilloPiura, 8), ahora); err != nil {
			t.Errorf("Apartar(Trujillo-Piura) = %v, quiere nil", err)
		}
	})

	compra, err := apartar(t, repositorio, pedido("luis", limaTrujillo, 1), ahora)
	if err != nil {
		t.Fatalf("Apartar() = %v", err)
	}
	mas := func(asiento int) aplicacion.Pedido {
		p := pedido("luis", limaTrujillo, asiento)
		p.CompraID = compra.ID
		return p
	}

	t.Run("agregar asientos no alarga el plazo de la compra", func(t *testing.T) {
		despues, err := apartar(t, repositorio, mas(2), ahora.Add(4*time.Minute))
		if err != nil || !despues.VenceEn.Equal(ahora.Add(10*time.Minute)) || len(despues.Asientos) != 2 {
			t.Errorf("Apartar() = (%+v, %v), quiere dos asientos que vencen a los 10 minutos del primero", despues, err)
		}
	})

	t.Run("repetir el pedido no cambia nada", func(t *testing.T) {
		repetida, err := apartar(t, repositorio, mas(2), ahora)
		if err != nil || len(repetida.Asientos) != 2 {
			t.Errorf("Apartar() repetido = (%+v, %v), quiere los mismos dos asientos", repetida, err)
		}
	})

	t.Run("no aparta un sexto asiento", func(t *testing.T) {
		for asiento := 3; asiento <= 5; asiento++ {
			if _, err := apartar(t, repositorio, mas(asiento), ahora); err != nil {
				t.Fatalf("Apartar(%d) = %v", asiento, err)
			}
		}
		if _, err := apartar(t, repositorio, mas(6), ahora); !errors.Is(err, dominio.ErrDemasiadosAsientos) {
			t.Errorf("Apartar(sexto) = %v, quiere %v", err, dominio.ErrDemasiadosAsientos)
		}
	})

	t.Run("nadie usa la compra de otro", func(t *testing.T) {
		ajeno := mas(6)
		ajeno.Titular = "eva"
		if _, err := apartar(t, repositorio, ajeno, ahora); !errors.Is(err, dominio.ErrCompraNoExiste) {
			t.Errorf("Apartar() con la compra de otro = %v, quiere %v", err, dominio.ErrCompraNoExiste)
		}
		if _, err := repositorio.Compra(t.Context(), "no-es-un-id", "luis"); !errors.Is(err, dominio.ErrCompraNoExiste) {
			t.Errorf("Compra(id mal escrito) = %v, quiere %v", err, dominio.ErrCompraNoExiste)
		}
	})

	t.Run("una compra es de un solo viaje", func(t *testing.T) {
		otro := mas(6)
		otro.Tramo = trujilloPiura
		if _, err := apartar(t, repositorio, otro, ahora); !errors.Is(err, dominio.ErrCompraDeOtroViaje) {
			t.Errorf("Apartar() en otro tramo = %v, quiere %v", err, dominio.ErrCompraDeOtroViaje)
		}
	})

	t.Run("el mapa distingue los asientos propios de los de otros", func(t *testing.T) {
		if obtenido := estadoDe(t, repositorio, salida, limaTrujillo, compra.ID, 1, ahora); obtenido != dominio.Tuyo {
			t.Errorf("estado para su compra = %q, quiere %q", obtenido, dominio.Tuyo)
		}
		if obtenido := estadoDe(t, repositorio, salida, limaTrujillo, "", 1, ahora); obtenido != dominio.Ocupado {
			t.Errorf("estado para otro = %q, quiere %q", obtenido, dominio.Ocupado)
		}
		if obtenido := estadoDe(t, repositorio, salida, limaTrujillo, "", 8, ahora); obtenido != dominio.Vendido {
			t.Errorf("estado del vendido = %q, quiere %q", obtenido, dominio.Vendido)
		}
	})

	t.Run("a los 11 minutos otra persona aparta sin esperar la limpieza", func(t *testing.T) {
		despues := ahora.Add(11 * time.Minute)
		if obtenido := estadoDe(t, repositorio, salida, limaTrujillo, "", 1, despues); obtenido != dominio.Libre {
			t.Errorf("estado de un apartado vencido = %q, quiere %q", obtenido, dominio.Libre)
		}
		if _, err := apartar(t, repositorio, pedido("eva", limaTrujillo, 1), despues); err != nil {
			t.Errorf("Apartar() de un apartado vencido = %v, quiere nil", err)
		}
		if _, err := apartar(t, repositorio, mas(6), despues); !errors.Is(err, dominio.ErrCompraVencida) {
			t.Errorf("Apartar() en una compra vencida = %v, quiere %v", err, dominio.ErrCompraVencida)
		}
	})
}

func TestSoltarYLimiteDeCompras(t *testing.T) {
	_, repositorio, salida := conSalida(t)
	pedido := func(asiento int) aplicacion.Pedido {
		return aplicacion.Pedido{SalidaID: salida, Tramo: limaTrujillo, Titular: "ana", Asiento: asiento}
	}
	primera, err := apartar(t, repositorio, pedido(1), ahora)
	if err != nil {
		t.Fatalf("Apartar() = %v", err)
	}
	if _, err := apartar(t, repositorio, pedido(2), ahora); err != nil {
		t.Fatalf("Apartar() = %v", err)
	}

	t.Run("no deja una tercera compra con apartados", func(t *testing.T) {
		if _, err := apartar(t, repositorio, pedido(3), ahora); !errors.Is(err, dominio.ErrDemasiadasCompras) {
			t.Errorf("Apartar() de una tercera compra = %v, quiere %v", err, dominio.ErrDemasiadasCompras)
		}
	})

	t.Run("soltar libera al instante y la compra vacía deja de contar", func(t *testing.T) {
		for range 2 {
			err := repositorio.Soltar(t.Context(), primera.ID, "ana", 1)
			if err != nil {
				t.Fatalf("Soltar() = %v", err)
			}
		}
		if obtenido := estadoDe(t, repositorio, salida, limaTrujillo, "", 1, ahora); obtenido != dominio.Libre {
			t.Errorf("estado tras soltar = %q, quiere %q", obtenido, dominio.Libre)
		}
		if _, err := apartar(t, repositorio, pedido(3), ahora); err != nil {
			t.Errorf("Apartar() tras soltar = %v, quiere nil", err)
		}
	})

	t.Run("un viaje que no existe no tiene mapa", func(t *testing.T) {
		_, err := repositorio.Mapa(t.Context(), salida, programacion.Tramo{Origen: 3, Destino: 9}, "", ahora)
		if !errors.Is(err, dominio.ErrViajeNoDisponible) {
			t.Errorf("Mapa() = %v, quiere %v", err, dominio.ErrViajeNoDisponible)
		}
	})
}

func TestLiberarVencidos(t *testing.T) {
	_, repositorio, salida := conSalida(t)
	pedido := aplicacion.Pedido{SalidaID: salida, Tramo: limaTrujillo, Titular: "ana", Asiento: 1}
	compra, err := apartar(t, repositorio, pedido, ahora)
	if err != nil {
		t.Fatalf("Apartar() = %v", err)
	}

	for _, p := range []struct {
		en     time.Duration
		quiere int
	}{{en: 9 * time.Minute, quiere: 0}, {en: 10 * time.Minute, quiere: 1}, {en: 11 * time.Minute, quiere: 0}} {
		liberadas, err := repositorio.LiberarVencidos(t.Context(), ahora.Add(p.en))
		if err != nil || liberadas != p.quiere {
			t.Errorf("LiberarVencidos(a los %v) = (%d, %v), quiere (%d, nil)", p.en, liberadas, err, p.quiere)
		}
	}
	if _, err := repositorio.Compra(t.Context(), compra.ID, "ana"); !errors.Is(err, dominio.ErrCompraNoExiste) {
		t.Errorf("Compra() liberada = %v, quiere %v", err, dominio.ErrCompraNoExiste)
	}
}

func TestAvisosDeAsientos(t *testing.T) {
	pool, repositorio, salida := conSalida(t)
	avisos := func() []string {
		t.Helper()
		var obtenidos []string
		err := pool.QueryRow(t.Context(), `SELECT array_agg(tipo || ' ' || grupo || ' ' || (datos->>'asiento') || ' ' || (datos->>'estado') ORDER BY orden)
			FROM eventos WHERE tema = 'asientos'`).Scan(&obtenidos)
		if err != nil {
			t.Fatalf("leer los eventos: %v", err)
		}
		return obtenidos
	}
	pedido := aplicacion.Pedido{SalidaID: salida, Tramo: limaTrujillo, Titular: "ana", Asiento: 1}
	compra, err := apartar(t, repositorio, pedido, ahora)
	if err != nil {
		t.Fatalf("Apartar() = %v", err)
	}
	pedido.CompraID, pedido.Asiento = compra.ID, 2
	for range 2 {
		if _, err := apartar(t, repositorio, pedido, ahora); err != nil {
			t.Fatalf("Apartar() = %v", err)
		}
		if err := repositorio.Soltar(t.Context(), compra.ID, "ana", 1); err != nil {
			t.Fatalf("Soltar() = %v", err)
		}
	}
	if _, err := repositorio.LiberarVencidos(t.Context(), ahora.Add(11*time.Minute)); err != nil {
		t.Fatalf("LiberarVencidos() = %v", err)
	}
	if _, err := apartar(t, repositorio, aplicacion.Pedido{SalidaID: salida, Tramo: limaTrujillo, Titular: "eva", Asiento: 99, CompraID: noExiste}, ahora); err == nil {
		t.Fatal("Apartar() con una compra que no existe = nil, quiere un error")
	}

	grupo := fmt.Sprintf("salida-%d", salida)
	quiere := []string{
		"AsientoApartado " + grupo + " 1 apartado",
		"AsientoApartado " + grupo + " 2 apartado",
		"AsientoLiberado " + grupo + " 1 libre",
		"AsientoLiberado " + grupo + " 2 libre",
	}
	if diff := cmp.Diff(quiere, avisos()); diff != "" {
		t.Errorf("avisos (-quiere +obtenido):\n%s", diff)
	}
}

const noExiste = "00000000-0000-0000-0000-000000000000"

func TestGuardarViajeros(t *testing.T) {
	pool, repositorio, salida := conSalida(t)
	comprar := func(titular string, tramo programacion.Tramo, asiento int, en time.Time) dominio.Compra {
		t.Helper()
		compra, err := apartar(t, repositorio, aplicacion.Pedido{SalidaID: salida, Tramo: tramo, Titular: titular, Asiento: asiento}, en)
		if err != nil {
			t.Fatalf("Apartar() = %v", err)
		}
		return compra
	}
	persona := func(asiento int, huella string) aplicacion.ViajerosProtegidos {
		return aplicacion.ViajerosProtegidos{Pasajeros: []aplicacion.PasajeroProtegido{{Asiento: asiento, Huella: []byte(huella), Datos: []byte("cifrado")}}, Contacto: []byte("cifrado")}
	}
	primera := comprar("ana", limaTrujillo, 1, ahora)
	segunda := comprar("luis", limaChiclayo, 2, ahora)
	otroTramo := comprar("eva", trujilloPiura, 3, ahora)

	for range 2 {
		if err := repositorio.GuardarViajeros(t.Context(), primera, persona(1, "dni-1"), ahora); err != nil {
			t.Fatalf("GuardarViajeros() = %v, quiere nil también al corregir los datos", err)
		}
	}
	if err := repositorio.GuardarViajeros(t.Context(), segunda, persona(2, "dni-1"), ahora); !errors.Is(err, dominio.ErrDocumentoRepetido) {
		t.Errorf("la misma persona en un tramo que se cruza = %v, quiere %v", err, dominio.ErrDocumentoRepetido)
	}
	if err := repositorio.GuardarViajeros(t.Context(), otroTramo, persona(3, "dni-1"), ahora); err != nil {
		t.Errorf("la misma persona en un tramo que no se cruza = %v, quiere nil", err)
	}
	despues := ahora.Add(11 * time.Minute)
	if err := repositorio.GuardarViajeros(t.Context(), segunda, persona(2, "dni-2"), despues); !errors.Is(err, dominio.ErrCompraVencida) {
		t.Errorf("con los apartados vencidos = %v, quiere %v", err, dominio.ErrCompraVencida)
	}
	nueva := comprar("sol", limaTrujillo, 4, despues)
	if err := repositorio.GuardarViajeros(t.Context(), nueva, persona(4, "dni-1"), despues); err != nil {
		t.Errorf("un documento de una compra vencida = %v, quiere nil sin esperar la limpieza", err)
	}
	var contactos int
	if err := pool.QueryRow(t.Context(), "SELECT count(*) FROM contactos").Scan(&contactos); err != nil || contactos == 0 {
		t.Errorf("contactos guardados = (%d, %v)", contactos, err)
	}
}

func TestLimiteDeComprasPorContacto(t *testing.T) {
	_, repositorio, salida := conSalida(t)
	asiento := 0
	comprar := func(titular string, en time.Time) dominio.Compra {
		t.Helper()
		asiento++
		compra, err := apartar(t, repositorio, aplicacion.Pedido{SalidaID: salida, Tramo: limaTrujillo, Titular: titular, Asiento: asiento}, en)
		if err != nil {
			t.Fatalf("Apartar() = %v", err)
		}
		return compra
	}
	contacto := func(compra dominio.Compra, correo, documento string) aplicacion.ViajerosProtegidos {
		return aplicacion.ViajerosProtegidos{
			Pasajeros:    []aplicacion.PasajeroProtegido{{Asiento: compra.Asientos[0].Asiento, Huella: []byte(fmt.Sprintf("pasajero-%d", compra.Asientos[0].Asiento)), Datos: []byte("cifrado")}},
			Contacto:     []byte("cifrado"),
			HuellaCorreo: []byte(correo), HuellaDocumento: []byte(documento),
		}
	}
	guardar := func(compra dominio.Compra, correo, documento string, en time.Time) error {
		t.Helper()
		return repositorio.GuardarViajeros(t.Context(), compra, contacto(compra, correo, documento), en)
	}
	primera := comprar("navegador:a", ahora)
	segunda := comprar("navegador:b", ahora)
	if err := guardar(primera, "ana@correo", "DNI 1", ahora); err != nil {
		t.Fatalf("primera compra = %v", err)
	}
	if err := guardar(segunda, "ana@correo", "DNI 1", ahora); err != nil {
		t.Fatalf("segunda compra = %v", err)
	}

	t.Run("no deja una tercera compra con el mismo correo desde otro navegador", func(t *testing.T) {
		tercera := comprar("navegador:c", ahora)
		if err := guardar(tercera, "ana@correo", "DNI 9", ahora); !errors.Is(err, dominio.ErrDemasiadasCompras) {
			t.Errorf("GuardarViajeros() = %v, quiere %v", err, dominio.ErrDemasiadasCompras)
		}
	})

	t.Run("no deja una tercera compra con el mismo documento y otro correo", func(t *testing.T) {
		tercera := comprar("navegador:d", ahora)
		if err := guardar(tercera, "otro@correo", "DNI 1", ahora); !errors.Is(err, dominio.ErrDemasiadasCompras) {
			t.Errorf("GuardarViajeros() = %v, quiere %v", err, dominio.ErrDemasiadasCompras)
		}
	})

	t.Run("corregir los datos de una compra no la cuenta dos veces", func(t *testing.T) {
		if err := guardar(primera, "ana@correo", "DNI 1", ahora); err != nil {
			t.Errorf("GuardarViajeros() = %v, quiere nil", err)
		}
	})

	t.Run("otra persona compra sin problema", func(t *testing.T) {
		if err := guardar(comprar("navegador:e", ahora), "luis@correo", "DNI 2", ahora); err != nil {
			t.Errorf("GuardarViajeros() = %v, quiere nil", err)
		}
	})

	t.Run("las compras vencidas dejan de contar", func(t *testing.T) {
		despues := ahora.Add(dominio.DuracionDelApartado)
		if err := guardar(comprar("navegador:f", despues), "ana@correo", "DNI 1", despues); err != nil {
			t.Errorf("GuardarViajeros() = %v, quiere nil", err)
		}
	})
}

func TestLimiteDeComprasPorContactoALaVez(t *testing.T) {
	_, repositorio, salida := conSalida(t)
	compras := make([]dominio.Compra, 3)
	for i := range compras {
		compra, err := apartar(t, repositorio, aplicacion.Pedido{SalidaID: salida, Tramo: limaTrujillo, Titular: fmt.Sprintf("navegador:%d", i), Asiento: i + 1}, ahora)
		if err != nil {
			t.Fatalf("Apartar() = %v", err)
		}
		compras[i] = compra
	}
	var (
		wg      sync.WaitGroup
		mu      sync.Mutex
		pasan   int
		frenada int
	)
	for i, compra := range compras {
		wg.Go(func() {
			err := repositorio.GuardarViajeros(t.Context(), compra, aplicacion.ViajerosProtegidos{
				Pasajeros:    []aplicacion.PasajeroProtegido{{Asiento: i + 1, Huella: []byte(fmt.Sprintf("pasajero-%d", i)), Datos: []byte("cifrado")}},
				Contacto:     []byte("cifrado"),
				HuellaCorreo: []byte("ana@correo"), HuellaDocumento: []byte("DNI 1"),
			}, ahora)
			mu.Lock()
			defer mu.Unlock()
			switch {
			case err == nil:
				pasan++
			case errors.Is(err, dominio.ErrDemasiadasCompras):
				frenada++
			default:
				t.Errorf("GuardarViajeros() = %v", err)
			}
		})
	}
	wg.Wait()

	if pasan != dominio.MaximoComprasEnCurso || frenada != 1 {
		t.Errorf("tres compras a la vez del mismo correo = %d pasan y %d frenadas, quiere %d y 1", pasan, frenada, dominio.MaximoComprasEnCurso)
	}
}
