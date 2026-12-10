-- La base impide que dos compras tengan el mismo asiento en tramos que se cruzan, aunque la API
-- corra en varias tareas a la vez.

-- +goose Up
CREATE TABLE apartados (
  compra_id uuid NOT NULL REFERENCES compras ON DELETE CASCADE,
  salida_id bigint NOT NULL REFERENCES salidas,
  asiento smallint NOT NULL CHECK (asiento >= 1),
  origen smallint NOT NULL CHECK (origen >= 1),
  destino smallint NOT NULL,
  necesita_preferencial boolean NOT NULL DEFAULT false,
  PRIMARY KEY (compra_id, asiento),
  CHECK (destino > origen),
  CONSTRAINT asiento_apartado EXCLUDE USING gist (
    salida_id WITH =, asiento WITH =, int4range(origen, destino) WITH &&
  )
);

-- +goose Down
DROP TABLE apartados;
