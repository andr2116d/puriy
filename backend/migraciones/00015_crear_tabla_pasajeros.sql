-- Quién viaja en cada asiento apartado. Los datos llegan cifrados; la huella del documento deja que
-- la base impida que una persona ocupe dos asientos en tramos que se cruzan sin leer el documento.

-- +goose Up
CREATE TABLE pasajeros (
  compra_id uuid NOT NULL,
  salida_id bigint NOT NULL REFERENCES salidas,
  asiento smallint NOT NULL,
  origen smallint NOT NULL CHECK (origen >= 1),
  destino smallint NOT NULL,
  huella bytea NOT NULL,
  datos bytea NOT NULL,
  PRIMARY KEY (compra_id, asiento),
  FOREIGN KEY (compra_id, asiento) REFERENCES apartados ON DELETE CASCADE,
  CHECK (destino > origen),
  CONSTRAINT documento_repetido EXCLUDE USING gist (
    salida_id WITH =, huella WITH =, int4range(origen, destino) WITH &&
  )
);

-- +goose Down
DROP TABLE pasajeros;
