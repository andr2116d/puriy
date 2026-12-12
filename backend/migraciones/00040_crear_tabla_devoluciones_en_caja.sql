-- +goose Up
-- El efectivo de una venta anulada sale de una caja abierta, que puede ser la misma que vendió o la de
-- otro turno. Aquí queda de cuál salió. Como cada venta se anula una sola vez, tampoco se devuelve dos
-- veces, y la API no corrige ni borra lo que ya se devolvió.
CREATE TABLE devoluciones_en_caja (
  venta_id uuid PRIMARY KEY REFERENCES anulaciones (venta_id),
  caja_id uuid NOT NULL REFERENCES cajas,
  monto_centimos integer NOT NULL CHECK (monto_centimos > 0)
);
CREATE INDEX devoluciones_por_caja ON devoluciones_en_caja (caja_id);
REVOKE UPDATE, DELETE ON devoluciones_en_caja FROM puriy_api;

-- +goose Down
DROP TABLE devoluciones_en_caja;
