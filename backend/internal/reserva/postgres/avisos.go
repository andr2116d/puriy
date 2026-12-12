package postgres

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"

	eventos "github.com/andr2116d/puriy/backend/internal/eventos/dominio"
	eventospostgres "github.com/andr2116d/puriy/backend/internal/eventos/postgres"
)

const temaAsientos = "asientos"

type tipoDeCambio struct {
	evento string
	estado string
}

var (
	apartado = tipoDeCambio{evento: "AsientoApartado", estado: "apartado"}
	liberado = tipoDeCambio{evento: "AsientoLiberado", estado: "libre"}
)

// cambio es lo que reciben quienes miran el mapa de una salida. No dice quién apartó el asiento.
type cambio struct {
	SalidaID int64  `json:"salidaId"`
	Asiento  int    `json:"asiento"`
	Origen   int    `json:"origen"`
	Destino  int    `json:"destino"`
	Estado   string `json:"estado"`
}

// avisar guarda el evento en la misma transacción que el cambio. Los de una salida van en el mismo
// grupo, así llegan en el orden en que pasaron.
func avisar(ctx context.Context, tx pgx.Tx, tipo tipoDeCambio, c cambio) error {
	c.Estado = tipo.estado
	datos, err := json.Marshal(c)
	if err != nil {
		return err
	}
	evento, err := eventos.Nuevo(temaAsientos, tipo.evento, fmt.Sprintf("salida-%d", c.SalidaID), datos)
	if err != nil {
		return err
	}
	return eventospostgres.Guardar(ctx, tx, evento)
}

// liberar corre un borrado de apartados que devuelve salida, asiento, origen y destino, y avisa cada
// asiento que quedó libre.
func liberar(ctx context.Context, tx pgx.Tx, borrado string, argumentos ...any) error {
	filas, err := tx.Query(ctx, borrado, argumentos...)
	if err != nil {
		return err
	}
	cambios, err := pgx.CollectRows(filas, func(fila pgx.CollectableRow) (cambio, error) {
		var c cambio
		err := fila.Scan(&c.SalidaID, &c.Asiento, &c.Origen, &c.Destino)
		return c, err
	})
	if err != nil {
		return err
	}
	for _, c := range cambios {
		if err := avisar(ctx, tx, liberado, c); err != nil {
			return err
		}
	}
	return nil
}
