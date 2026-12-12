package postgres_test

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/andr2116d/puriy/backend/internal/reserva/aplicacion"
	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
	"github.com/andr2116d/puriy/backend/internal/reserva/postgres"
)

var _ aplicacion.Ventas = (*postgres.Repositorio)(nil)

func ventaDeCodigo(t *testing.T, pool *pgxpool.Pool, codigo string) (venta string) {
	t.Helper()
	if err := pool.QueryRow(t.Context(), "SELECT id FROM ventas WHERE codigo = $1", codigo).Scan(&venta); err != nil {
		t.Fatalf("leer la venta %s: %v", codigo, err)
	}
	return venta
}

// conBoleto deja el boleto del asiento como lo deja la Lambda que lo genera.
func conBoleto(t *testing.T, pool *pgxpool.Pool, venta string, asiento int) {
	t.Helper()
	clave := fmt.Sprintf("boletos/%s/%d.pdf", venta, asiento)
	if _, err := pool.Exec(t.Context(), "INSERT INTO boletos (venta_id, asiento, clave) VALUES ($1, $2, $3)", venta, asiento, clave); err != nil {
		t.Fatalf("guardar el boleto: %v", err)
	}
}

// conComprobanteEmitido deja la boleta de la venta como la deja la Lambda de comprobantes.
func conComprobanteEmitido(t *testing.T, pool *pgxpool.Pool, venta string) {
	t.Helper()
	base := "ventas/" + venta + "/B001-1"
	_, err := pool.Exec(t.Context(), `INSERT INTO comprobantes (venta_id, tipo, serie, numero, estado, pdf, xml, constancia, emitido_en)
		VALUES ($1, 'boleta', 'B001', (SELECT coalesce(max(numero), 0) + 1 FROM comprobantes WHERE serie = 'B001'), 'emitido', $2, $3, $4, now())`,
		venta, base+".pdf", base+".xml", base+"-constancia.xml")
	if err != nil {
		t.Fatalf("guardar el comprobante: %v", err)
	}
}

func TestCompraHecha(t *testing.T) {
	pool, repositorio, salida := conSalida(t)
	compra := conPasajero(t, repositorio, salida, "navegador:ana", 1, "dni-1", ahora)
	pago, _, err := repositorio.Iniciar(t.Context(), compra.ID, compra.Titular, ahora)
	if err != nil {
		t.Fatalf("Iniciar() = %v", err)
	}
	vendido, err := repositorio.Confirmar(t.Context(), pago, "chr_1", ahora)
	if err != nil {
		t.Fatalf("Confirmar() = %v", err)
	}
	documento := []byte("documento-navegador:ana")

	t.Run("encuentra la compra con el código y el documento de quien compró", func(t *testing.T) {
		obtenida, err := repositorio.CompraHecha(t.Context(), vendido.Codigo, documento)
		if err != nil {
			t.Fatalf("CompraHecha() = %v", err)
		}
		quiere := dominio.CompraHecha{
			Codigo: vendido.Codigo, Origen: "Lima", Destino: "Trujillo",
			SaleEn:   time.Date(2027, 1, 10, 20, 0, 0, 0, time.FixedZone("", -5*60*60)),
			Asientos: []int{1}, TotalCentimos: 4500,
			Documentos: dominio.Documentos{BoletosListos: []int{}},
		}
		if diff := cmp.Diff(quiere, obtenida, cmp.Comparer(func(a, b time.Time) bool { return a.Equal(b) })); diff != "" {
			t.Errorf("CompraHecha() (-quiere +obtenido):\n%s", diff)
		}
	})

	t.Run("dice qué boletos y si el comprobante ya se pueden bajar", func(t *testing.T) {
		venta := ventaDeCodigo(t, pool, vendido.Codigo)
		conBoleto(t, pool, venta, 1)
		conComprobanteEmitido(t, pool, venta)

		obtenida, err := repositorio.CompraHecha(t.Context(), vendido.Codigo, documento)

		quiere := dominio.Documentos{BoletosListos: []int{1}, ComprobanteListo: true}
		if err != nil || !cmp.Equal(obtenida.Documentos, quiere) {
			t.Errorf("CompraHecha() documentos = (%+v, %v), quiere %+v", obtenida.Documentos, err, quiere)
		}
	})

	t.Run("con otro documento no la encuentra", func(t *testing.T) {
		if _, err := repositorio.CompraHecha(t.Context(), vendido.Codigo, []byte("documento-de-otra")); !errors.Is(err, dominio.ErrCompraNoEncontrada) {
			t.Errorf("CompraHecha() = %v, quiere %v", err, dominio.ErrCompraNoEncontrada)
		}
	})

	t.Run("con otro código no la encuentra", func(t *testing.T) {
		if _, err := repositorio.CompraHecha(t.Context(), "ZZZZZZ", documento); !errors.Is(err, dominio.ErrCompraNoEncontrada) {
			t.Errorf("CompraHecha() = %v, quiere %v", err, dominio.ErrCompraNoEncontrada)
		}
	})

	t.Run("una compra anulada se ve anulada, con sus asientos y sin boletos que bajar", func(t *testing.T) {
		if _, err := repositorio.Anular(t.Context(), ventaDeCodigo(t, pool, vendido.Codigo), "pedido del pasajero", "supervisor-1", ahora); err != nil {
			t.Fatalf("Anular() = %v", err)
		}

		obtenida, err := repositorio.CompraHecha(t.Context(), vendido.Codigo, documento)

		if err != nil || !obtenida.Anulada || !cmp.Equal(obtenida.Asientos, []int{1}) {
			t.Errorf("CompraHecha() = (%+v, %v), quiere anulada con el asiento 1", obtenida, err)
		}
		if quiere := (dominio.Documentos{BoletosListos: []int{}, ComprobanteListo: true}); !cmp.Equal(obtenida.Documentos, quiere) {
			t.Errorf("CompraHecha() documentos = %+v, quiere %+v: un boleto anulado ya no sirve", obtenida.Documentos, quiere)
		}
	})
}
