package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	caja "github.com/andr2116d/puriy/backend/internal/caja/dominio"
	eventos "github.com/andr2116d/puriy/backend/internal/eventos/dominio"
	eventospostgres "github.com/andr2116d/puriy/backend/internal/eventos/postgres"
	"github.com/andr2116d/puriy/backend/internal/reserva/dominio"
)

const (
	temaVentas     = "ventas"
	codigoRepetido = "23505"
	// Un código repetido es muy raro; con estos intentos no se pierde una venta por eso.
	intentosDeCodigo = 5
	// Los apartados de un pago en revisión se quedan hasta que alguien lo resuelva.
	hastaResolver = 100 * 365 * 24 * time.Hour
)

var vendido = tipoDeCambio{evento: "AsientoVendido", estado: "vendido"}

// detalle es la copia de lo que se cobra.
type detalle struct {
	Asientos        []dominio.AsientoCobrado
	Contacto        []byte
	HuellaCorreo    []byte
	HuellaDocumento []byte
}

// asientosACobrar son los apartados de la compra con su precio y los datos de quien viaja.
const asientosACobrar = `
SELECT a.asiento, t.precio_centimos, p.huella, p.datos
FROM apartados a
JOIN salidas s ON s.id = a.salida_id
JOIN asientos b ON b.bus_id = s.bus_id AND b.numero = a.asiento
JOIN pisos pi ON pi.bus_id = b.bus_id AND pi.numero = b.piso
JOIN tarifas t ON t.salida_id = a.salida_id AND t.origen = a.origen AND t.destino = a.destino AND t.tipo_asiento = pi.tipo_asiento
LEFT JOIN pasajeros p ON p.compra_id = a.compra_id AND p.asiento = a.asiento
WHERE a.compra_id = $1
ORDER BY a.asiento`

func leerAsientos(ctx context.Context, db consultor, compraID string) ([]dominio.AsientoCobrado, int64, error) {
	filas, err := db.Query(ctx, asientosACobrar, compraID)
	if err != nil {
		return nil, 0, err
	}
	asientos, err := pgx.CollectRows(filas, pgx.RowToStructByPos[dominio.AsientoCobrado])
	var total int64
	for _, a := range asientos {
		total += a.PrecioCentimos
	}
	return asientos, total, err
}

const columnasDePago = `p.id, p.compra_id::text, p.titular, p.salida_id, p.origen, p.destino, p.monto_centimos,
	p.estado, p.detalle, COALESCE(v.codigo, '')
	FROM pagos p LEFT JOIN ventas v ON v.pago_id = p.id`

func leerPago(fila pgx.Row) (dominio.Pago, error) {
	var (
		pago     dominio.Pago
		guardado []byte
		copia    detalle
	)
	err := fila.Scan(&pago.ID, &pago.CompraID, &pago.Titular, &pago.SalidaID, &pago.Tramo.Origen, &pago.Tramo.Destino,
		&pago.MontoCentimos, &pago.Estado, &guardado, &pago.Codigo)
	if err != nil {
		return dominio.Pago{}, err
	}
	if err := json.Unmarshal(guardado, &copia); err != nil {
		return dominio.Pago{}, err
	}
	pago.Asientos, pago.Contacto = copia.Asientos, copia.Contacto
	pago.HuellaCorreo, pago.HuellaDocumento = copia.HuellaCorreo, copia.HuellaDocumento
	return pago, nil
}

// ultimoPago devuelve falso si la compra nunca tuvo un cobro de ese titular.
func ultimoPago(ctx context.Context, db consultor, compraID, titular string) (dominio.Pago, bool, error) {
	pago, err := leerPago(db.QueryRow(ctx, "SELECT "+columnasDePago+`
		WHERE p.compra_id::text = $1 AND p.titular = $2 ORDER BY p.creado_en DESC, p.id DESC LIMIT 1`, compraID, titular))
	if errors.Is(err, pgx.ErrNoRows) {
		return dominio.Pago{}, false, nil
	}
	if err != nil {
		return dominio.Pago{}, false, err
	}
	return pago, true, nil
}

// sinPagoEnMarcha falla si la compra se está cobrando o está en revisión: mientras tanto sus asientos
// y sus datos no cambian.
func sinPagoEnMarcha(ctx context.Context, tx pgx.Tx, compraID string) error {
	var hay bool
	err := tx.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM pagos WHERE compra_id::text = $1 AND estado IN ('en_curso', 'en_revision'))", compraID).Scan(&hay)
	if err == nil && hay {
		return dominio.ErrPagoEnCurso
	}
	return err
}

func (r *Repositorio) Resumen(ctx context.Context, compraID, titular string, ahora time.Time) (dominio.Pago, error) {
	pago, hay, err := ultimoPago(ctx, r.pool, compraID, titular)
	if err != nil {
		return dominio.Pago{}, fmt.Errorf("leer el pago: %w", err)
	}
	if hay && pago.Estado != dominio.Rechazado {
		return pago, nil
	}
	compra, err := leerCompra(ctx, r.pool, compraID, titular, "")
	if err != nil {
		return dominio.Pago{}, fmt.Errorf("leer la compra a pagar: %w", err)
	}
	if !compra.Vigente(ahora) {
		return dominio.Pago{}, dominio.ErrCompraVencida
	}
	asientos, total, err := leerAsientos(ctx, r.pool, compraID)
	if err != nil {
		return dominio.Pago{}, fmt.Errorf("leer los asientos a pagar: %w", err)
	}
	return dominio.Pago{
		CompraID: compraID, Titular: titular, SalidaID: compra.SalidaID, Tramo: compra.Tramo,
		Asientos: asientos, MontoCentimos: total, Estado: dominio.PorPagar,
	}, nil
}

func (r *Repositorio) Iniciar(ctx context.Context, compraID, titular string, ahora time.Time) (dominio.Pago, bool, error) {
	var (
		pago  dominio.Pago
		nuevo bool
	)
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		if err := bloquear(ctx, tx, "pago:"+compraID); err != nil {
			return err
		}
		anterior, hay, err := ultimoPago(ctx, tx, compraID, titular)
		if err != nil {
			return err
		}
		if hay && anterior.Estado != dominio.Rechazado {
			pago = anterior
			return nil
		}
		if pago, err = prepararCobro(ctx, tx, compraID, titular, ahora); err != nil {
			return err
		}
		nuevo = true
		return anotarCobro(ctx, tx, &pago, caja.EnLinea, ahora)
	})
	if err != nil {
		return dominio.Pago{}, false, fmt.Errorf("iniciar el pago: %w", err)
	}
	return pago, nuevo, nil
}

// prepararCobro toma la compra y arma lo que se cobra, con la copia de sus asientos y de los datos de
// quien viaja y de quien compra.
func prepararCobro(ctx context.Context, tx pgx.Tx, compraID, titular string, ahora time.Time) (dominio.Pago, error) {
	compra, err := leerCompra(ctx, tx, compraID, titular, " FOR UPDATE")
	if err != nil {
		return dominio.Pago{}, err
	}
	if !compra.Vigente(ahora) {
		return dominio.Pago{}, dominio.ErrCompraVencida
	}
	if _, err := tx.Exec(ctx, "UPDATE compras SET vence_en = $2 WHERE id::text = $1", compraID, compra.VenceAlCobrar(ahora)); err != nil {
		return dominio.Pago{}, err
	}
	pago := dominio.Pago{CompraID: compraID, Titular: titular, SalidaID: compra.SalidaID, Tramo: compra.Tramo, Estado: dominio.EnCurso}
	if pago.Asientos, pago.MontoCentimos, err = leerAsientos(ctx, tx, compraID); err != nil {
		return dominio.Pago{}, err
	}
	err = tx.QueryRow(ctx, "SELECT datos, huella_correo, huella_documento FROM contactos WHERE compra_id::text = $1", compraID).
		Scan(&pago.Contacto, &pago.HuellaCorreo, &pago.HuellaDocumento)
	if errors.Is(err, pgx.ErrNoRows) || len(pago.Asientos) != len(compra.Asientos) {
		return dominio.Pago{}, dominio.ErrFaltanDatos
	}
	if err != nil {
		return dominio.Pago{}, err
	}
	if slices.ContainsFunc(pago.Asientos, func(a dominio.AsientoCobrado) bool { return a.Huella == nil }) {
		return dominio.Pago{}, dominio.ErrFaltanDatos
	}
	return pago, nil
}

// anotarCobro guarda el pago en marcha y le pone su identificador.
func anotarCobro(ctx context.Context, tx pgx.Tx, pago *dominio.Pago, medio caja.Medio, ahora time.Time) error {
	copia, err := json.Marshal(detalle{Asientos: pago.Asientos, Contacto: pago.Contacto, HuellaCorreo: pago.HuellaCorreo, HuellaDocumento: pago.HuellaDocumento})
	if err != nil {
		return err
	}
	return tx.QueryRow(ctx, `INSERT INTO pagos (compra_id, titular, salida_id, origen, destino, monto_centimos, estado, detalle, medio, creado_en)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10) RETURNING id`,
		pago.CompraID, pago.Titular, pago.SalidaID, pago.Tramo.Origen, pago.Tramo.Destino, pago.MontoCentimos, pago.Estado, copia, medio, ahora).Scan(&pago.ID)
}

func (r *Repositorio) Rechazar(ctx context.Context, pago dominio.Pago, motivo string) error {
	_, err := r.pool.Exec(ctx, "UPDATE pagos SET estado = $2, motivo = $3 WHERE id = $1", pago.ID, dominio.Rechazado, motivo)
	return err
}

func (r *Repositorio) Devolver(ctx context.Context, pago dominio.Pago, cargoID string) error {
	_, err := r.pool.Exec(ctx, "UPDATE pagos SET estado = $2, cargo_id = $3 WHERE id = $1", pago.ID, dominio.Devuelto, cargoID)
	return err
}

func (r *Repositorio) Revisar(ctx context.Context, pago dominio.Pago, cargoID string, ahora time.Time) error {
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		_, err := tx.Exec(ctx, "UPDATE pagos SET estado = $2, cargo_id = $3 WHERE id = $1", pago.ID, dominio.EnRevision, cargoID)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, "UPDATE compras SET vence_en = $2 WHERE id::text = $1", pago.CompraID, ahora.Add(hastaResolver))
		return err
	})
}

func (r *Repositorio) Confirmar(ctx context.Context, pago dominio.Pago, cargoID string, ahora time.Time) (dominio.Pago, error) {
	codigo, err := r.conCodigo(ctx, func(tx pgx.Tx, codigo string) error {
		de, err := procedenciaDe(ctx, tx, pago.CompraID)
		if err != nil {
			return err
		}
		return vender(ctx, tx, pago, de, cargoID, codigo, ahora)
	})
	if err != nil {
		return dominio.Pago{}, fmt.Errorf("confirmar la venta: %w", err)
	}
	pago.Estado, pago.Codigo = dominio.Aprobado, codigo
	return pago, nil
}

// conCodigo hace la venta en una transacción con un código de reserva nuevo, y la repite con otro si
// ese código ya existe.
func (r *Repositorio) conCodigo(ctx context.Context, venta func(tx pgx.Tx, codigo string) error) (string, error) {
	var err error
	for range intentosDeCodigo {
		codigo := dominio.NuevoCodigo()
		err = pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error { return venta(tx, codigo) })
		var errPG *pgconn.PgError
		if errors.As(err, &errPG) && errPG.Code == codigoRepetido && errPG.ConstraintName == "ventas_codigo_key" {
			continue
		}
		return codigo, err
	}
	return "", err
}

// vender hace toda la venta en una transacción: nunca queda un pago sin asientos ni asientos sin pago.
// Solo avanza un pago que sigue sin resolver, así un aviso repetido no vende dos veces.
func vender(ctx context.Context, tx pgx.Tx, pago dominio.Pago, de procedencia, cargoID, codigo string, ahora time.Time) error {
	if err := bloquearSinResolver(ctx, tx, pago.ID); err != nil {
		return err
	}
	for _, a := range pago.Asientos {
		if err := bloquear(ctx, tx, fmt.Sprintf("asiento:%d:%d", pago.SalidaID, a.Numero)); err != nil {
			return err
		}
		var perdido bool
		err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM asientos_vendidos
				WHERE salida_id = $1 AND (asiento = $2 OR huella = $3) AND origen < $5 AND destino > $4)
			OR EXISTS (SELECT 1 FROM apartados a JOIN compras c ON c.id = a.compra_id
				WHERE a.salida_id = $1 AND a.asiento = $2 AND a.origen < $5 AND a.destino > $4 AND c.vence_en > $6 AND c.id::text <> $7)`,
			pago.SalidaID, a.Numero, a.Huella, pago.Tramo.Origen, pago.Tramo.Destino, ahora, pago.CompraID).Scan(&perdido)
		if err != nil {
			return err
		}
		if perdido {
			return dominio.ErrAsientoPerdido
		}
	}
	var ventaID string
	err := tx.QueryRow(ctx, `INSERT INTO ventas (codigo, pago_id, salida_id, origen, destino, titular, total_centimos, contacto,
		huella_correo, huella_documento, creado_en, canal, caja_id) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13) RETURNING id`,
		codigo, pago.ID, pago.SalidaID, pago.Tramo.Origen, pago.Tramo.Destino, pago.Titular, pago.MontoCentimos, pago.Contacto,
		pago.HuellaCorreo, pago.HuellaDocumento, ahora, de.canal, de.cajaID).Scan(&ventaID)
	if err != nil {
		return err
	}
	numeros := make([]int, len(pago.Asientos))
	for i, a := range pago.Asientos {
		numeros[i] = a.Numero
		_, err := tx.Exec(ctx, `INSERT INTO asientos_vendidos (salida_id, asiento, origen, destino, venta_id, precio_centimos, huella, datos)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
			pago.SalidaID, a.Numero, pago.Tramo.Origen, pago.Tramo.Destino, ventaID, a.PrecioCentimos, a.Huella, a.Datos)
		if err != nil {
			return err
		}
		if err := avisar(ctx, tx, vendido, cambio{SalidaID: pago.SalidaID, Asiento: a.Numero, Origen: pago.Tramo.Origen, Destino: pago.Tramo.Destino}); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(ctx, "DELETE FROM compras WHERE id::text = $1", pago.CompraID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, "UPDATE pagos SET estado = $2, cargo_id = $3 WHERE id = $1", pago.ID, dominio.Aprobado, cargoID); err != nil {
		return err
	}
	return avisarVenta(ctx, tx, ventaID, codigo, pago, numeros)
}

// avisarVenta guarda VentaConfirmada. No lleva datos de personas: quien los necesite los lee de la
// base con su permiso.
func avisarVenta(ctx context.Context, tx pgx.Tx, ventaID, codigo string, pago dominio.Pago, asientos []int) error {
	datos, err := json.Marshal(struct {
		VentaID       string `json:"ventaId"`
		Codigo        string `json:"codigo"`
		SalidaID      int64  `json:"salidaId"`
		Asientos      []int  `json:"asientos"`
		MontoCentimos int64  `json:"montoCentimos"`
	}{ventaID, codigo, pago.SalidaID, asientos, pago.MontoCentimos})
	if err != nil {
		return err
	}
	evento, err := eventos.Nuevo(temaVentas, "VentaConfirmada", ventaID, datos)
	if err != nil {
		return err
	}
	return eventospostgres.Guardar(ctx, tx, evento)
}

// bloquearSinResolver toma el pago hasta el final de la transacción y falla con
// dominio.ErrPagoResuelto si otro proceso ya lo llevó a su estado final.
func bloquearSinResolver(ctx context.Context, tx pgx.Tx, pagoID string) error {
	var estado dominio.EstadoDePago
	if err := tx.QueryRow(ctx, "SELECT estado FROM pagos WHERE id::text = $1 FOR UPDATE", pagoID).Scan(&estado); err != nil {
		return err
	}
	if !(dominio.Pago{Estado: estado}).SinResolver() {
		return dominio.ErrPagoResuelto
	}
	return nil
}

func (r *Repositorio) Pago(ctx context.Context, pagoID string) (dominio.Pago, error) {
	var uuid pgtype.UUID
	if err := uuid.Scan(pagoID); err != nil {
		return dominio.Pago{}, dominio.ErrPagoNoExiste
	}
	pago, err := leerPago(r.pool.QueryRow(ctx, "SELECT "+columnasDePago+" WHERE p.id = $1", uuid))
	if errors.Is(err, pgx.ErrNoRows) {
		return dominio.Pago{}, dominio.ErrPagoNoExiste
	}
	if err != nil {
		return dominio.Pago{}, fmt.Errorf("leer el pago %s: %w", pagoID, err)
	}
	return pago, nil
}

func (r *Repositorio) SinResolver(ctx context.Context, hasta time.Time) ([]dominio.Pago, error) {
	filas, err := r.pool.Query(ctx, "SELECT "+columnasDePago+`
		WHERE p.estado IN ('en_curso', 'en_revision') AND p.creado_en <= $1 ORDER BY p.creado_en`, hasta)
	if err != nil {
		return nil, fmt.Errorf("leer los pagos sin resolver: %w", err)
	}
	pagos, err := pgx.CollectRows(filas, func(fila pgx.CollectableRow) (dominio.Pago, error) { return leerPago(fila) })
	if err != nil {
		return nil, fmt.Errorf("leer los pagos sin resolver: %w", err)
	}
	return pagos, nil
}

// Cancelar deja el pago en su estado final y suelta la compra con sus asientos, avisando cada uno.
// Una devolución también se avisa como evento, para que el correo le cuente a quien compró.
func (r *Repositorio) Cancelar(ctx context.Context, pago dominio.Pago, estado dominio.EstadoDePago, motivo, cargoID string) error {
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		if err := bloquearSinResolver(ctx, tx, pago.ID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, "UPDATE pagos SET estado = $2, motivo = $3, cargo_id = $4 WHERE id::text = $1", pago.ID, estado, motivo, cargoID)
		if err != nil {
			return err
		}
		err = liberar(ctx, tx, "DELETE FROM apartados WHERE compra_id::text = $1 RETURNING salida_id, asiento, origen, destino", pago.CompraID)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "DELETE FROM compras WHERE id::text = $1", pago.CompraID); err != nil {
			return err
		}
		if estado != dominio.Devuelto {
			return nil
		}
		return avisarDevolucion(ctx, tx, pago)
	})
	if err != nil {
		return fmt.Errorf("cancelar el pago %s: %w", pago.ID, err)
	}
	return nil
}

// avisarDevolucion guarda PagoDevuelto. No lleva datos de personas: el correo los lee de la base.
func avisarDevolucion(ctx context.Context, tx pgx.Tx, pago dominio.Pago) error {
	datos, err := json.Marshal(struct {
		PagoID        string `json:"pagoId"`
		CompraID      string `json:"compraId"`
		MontoCentimos int64  `json:"montoCentimos"`
	}{pago.ID, pago.CompraID, pago.MontoCentimos})
	if err != nil {
		return err
	}
	evento, err := eventos.Nuevo(temaVentas, "PagoDevuelto", pago.CompraID, datos)
	if err != nil {
		return err
	}
	return eventospostgres.Guardar(ctx, tx, evento)
}
