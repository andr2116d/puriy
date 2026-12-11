-- Los asientos de cada venta anulada. Al anular, el asiento queda libre para otra venta, pero la nota
-- de crédito y la auditoría necesitan saber qué se había vendido: precio y datos de quien viajaba.
-- Solo se guardan asientos de ventas que ya tienen su anulación, y la API no los corrige ni los borra.

-- +goose Up
CREATE TABLE asientos_anulados (
  venta_id uuid NOT NULL REFERENCES anulaciones (venta_id),
  salida_id bigint NOT NULL REFERENCES salidas,
  asiento smallint NOT NULL CHECK (asiento >= 1),
  origen smallint NOT NULL CHECK (origen >= 1),
  destino smallint NOT NULL,
  precio_centimos integer NOT NULL CHECK (precio_centimos > 0),
  huella bytea,
  datos bytea,
  PRIMARY KEY (venta_id, asiento),
  CHECK (destino > origen)
);

REVOKE UPDATE, DELETE ON asientos_anulados FROM puriy_api;

-- +goose Down
DROP TABLE asientos_anulados;