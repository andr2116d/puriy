-- +goose Up
-- Lo mínimo para saber qué asientos de una salida ya tienen pasajero y en qué tramo; la venta
-- completa la amplía en otra migración.
CREATE TABLE asientos_vendidos (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  salida_id bigint NOT NULL REFERENCES salidas,
  asiento smallint NOT NULL CHECK (asiento >= 1),
  origen smallint NOT NULL CHECK (origen >= 1),
  destino smallint NOT NULL,
  CHECK (destino > origen)
);

CREATE INDEX asientos_vendidos_salida ON asientos_vendidos (salida_id);

-- +goose Down
DROP TABLE asientos_vendidos;
