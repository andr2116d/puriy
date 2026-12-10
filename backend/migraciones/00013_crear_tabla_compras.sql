-- Una compra junta los asientos que una persona tiene apartados en un tramo de una salida. Su id es
-- la llave con la que quien compra sin cuenta vuelve a ella, por eso es aleatorio y no correlativo.

-- +goose Up
CREATE TABLE compras (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  salida_id bigint NOT NULL REFERENCES salidas,
  origen smallint NOT NULL CHECK (origen >= 1),
  destino smallint NOT NULL,
  titular text NOT NULL CHECK (titular <> ''),
  vence_en timestamptz NOT NULL,
  CHECK (destino > origen)
);

CREATE INDEX compras_titular ON compras (titular);
CREATE INDEX compras_vencimiento ON compras (vence_en);

-- +goose Down
DROP TABLE compras;
