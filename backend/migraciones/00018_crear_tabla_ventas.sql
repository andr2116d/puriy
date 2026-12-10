-- +goose Up
CREATE TABLE ventas (
  id uuid PRIMARY KEY DEFAULT uuidv7(),
  codigo text NOT NULL UNIQUE CHECK (codigo ~ '^[A-Z0-9]{6}$'),
  pago_id uuid NOT NULL UNIQUE REFERENCES pagos,
  salida_id bigint NOT NULL REFERENCES salidas,
  origen smallint NOT NULL CHECK (origen >= 1),
  destino smallint NOT NULL,
  titular text NOT NULL CHECK (titular <> ''),
  total_centimos integer NOT NULL CHECK (total_centimos > 0),
  contacto bytea NOT NULL,
  creado_en timestamptz NOT NULL DEFAULT now(),
  CHECK (destino > origen)
);

-- +goose Down
DROP TABLE ventas;
