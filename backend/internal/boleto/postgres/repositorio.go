// Package postgres lee de PostgreSQL lo que lleva el boleto de cada pasajero y anota los boletos
// generados.
package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/andr2116d/puriy/backend/internal/boleto/aplicacion"
	eventos "github.com/andr2116d/puriy/backend/internal/eventos/dominio"
	eventospostgres "github.com/andr2116d/puriy/backend/internal/eventos/postgres"
)

const temaVentas = "ventas"

var _ aplicacion.Repositorio = (*Repositorio)(nil)

type Repositorio struct {
	pool *pgxpool.Pool
}

func NuevoRepositorio(pool *pgxpool.Pool) *Repositorio {
	return &Repositorio{pool: pool}
}

// La hora es la que el bus pasa por la ciudad donde sube el pasajero, y la terminal es la de la
// salida si cambia la de la ruta. El id se compara como texto, así un id que no es uuid da «no
// existe» y no un error de la base.
const consultaVenta = `
SELECT v.codigo, o.ciudad, d.ciudad, t.nombre,
	s.sale_en + make_interval(mins => (
		SELECT sum(p.minutos_desde_anterior) FROM paradas p WHERE p.ruta_id = s.ruta_id AND p.orden <= v.origen)::int)
FROM ventas v
JOIN salidas s ON s.id = v.salida_id
JOIN paradas po ON po.ruta_id = s.ruta_id AND po.orden = v.origen
JOIN terminales o ON o.id = po.terminal_id
JOIN paradas pd ON pd.ruta_id = s.ruta_id AND pd.orden = v.destino
JOIN terminales d ON d.id = pd.terminal_id
LEFT JOIN terminales_de_salida r ON r.salida_id = s.id AND r.orden = v.origen
JOIN terminales t ON t.id = COALESCE(r.terminal_id, po.terminal_id)
WHERE v.id::text = $1`

// Solo los asientos que siguen vendidos: los de una venta anulada ya no llevan boleto.
const consultaAsientos = `
SELECT av.asiento::int, a.piso::int, pi.tipo_asiento, av.precio_centimos::bigint, av.datos, b.venta_id IS NOT NULL
FROM asientos_vendidos av
JOIN salidas s ON s.id = av.salida_id
JOIN asientos a ON a.bus_id = s.bus_id AND a.numero = av.asiento
JOIN pisos pi ON pi.bus_id = a.bus_id AND pi.numero = a.piso
LEFT JOIN boletos b ON b.venta_id = av.venta_id AND b.asiento = av.asiento
WHERE av.venta_id::text = $1
ORDER BY av.asiento`

func (r *Repositorio) Venta(ctx context.Context, ventaID string) (aplicacion.Venta, error) {
	venta := aplicacion.Venta{ID: ventaID}
	err := r.pool.QueryRow(ctx, consultaVenta, ventaID).Scan(&venta.Codigo, &venta.Origen, &venta.Destino, &venta.Terminal, &venta.Sale)
	if errors.Is(err, pgx.ErrNoRows) {
		return aplicacion.Venta{}, aplicacion.ErrVentaNoExiste
	}
	if err != nil {
		return aplicacion.Venta{}, fmt.Errorf("leer la venta %s: %w", ventaID, err)
	}
	filas, err := r.pool.Query(ctx, consultaAsientos, ventaID)
	if err != nil {
		return aplicacion.Venta{}, fmt.Errorf("leer los asientos de la venta %s: %w", ventaID, err)
	}
	venta.Asientos, err = pgx.CollectRows(filas, pgx.RowToStructByPos[aplicacion.Asiento])
	if err != nil {
		return aplicacion.Venta{}, fmt.Errorf("leer los asientos de la venta %s: %w", ventaID, err)
	}
	return venta, nil
}

type boletoNuevo struct {
	Asiento int    `json:"asiento"`
	Clave   string `json:"clave"`
}

// Anotar guarda los boletos y, en la misma transacción, avisa solo de los que no estaban: si el
// evento de la venta llega dos veces, el aviso de que los boletos están listos sale una sola vez.
func (r *Repositorio) Anotar(ctx context.Context, ventaID string, archivos []aplicacion.Archivo, ahora time.Time) error {
	asientos := make([]int, len(archivos))
	claves := make([]string, len(archivos))
	for i, a := range archivos {
		asientos[i], claves[i] = a.Asiento, a.Clave
	}
	return pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		filas, err := tx.Query(ctx, `INSERT INTO boletos (venta_id, asiento, clave, generado_en)
			SELECT $1::uuid, a.asiento, a.clave, $4 FROM unnest($2::int[], $3::text[]) AS a (asiento, clave)
			ON CONFLICT DO NOTHING
			RETURNING asiento::int, clave`, ventaID, asientos, claves, ahora)
		if err != nil {
			return fmt.Errorf("anotar los boletos de la venta %s: %w", ventaID, err)
		}
		nuevos, err := pgx.CollectRows(filas, pgx.RowToStructByPos[boletoNuevo])
		if err != nil {
			return fmt.Errorf("anotar los boletos de la venta %s: %w", ventaID, err)
		}
		if len(nuevos) == 0 {
			return nil
		}
		return avisar(ctx, tx, ventaID, nuevos)
	})
}

// avisar guarda BoletosGenerados en el tema de ventas, con el mismo grupo que la venta, así llega
// después de VentaConfirmada. No lleva datos de personas.
func avisar(ctx context.Context, tx pgx.Tx, ventaID string, boletos []boletoNuevo) error {
	datos, err := json.Marshal(struct {
		VentaID string        `json:"ventaId"`
		Boletos []boletoNuevo `json:"boletos"`
	}{ventaID, boletos})
	if err != nil {
		return err
	}
	evento, err := eventos.Nuevo(temaVentas, "BoletosGenerados", ventaID, datos)
	if err != nil {
		return err
	}
	return eventospostgres.Guardar(ctx, tx, evento)
}
