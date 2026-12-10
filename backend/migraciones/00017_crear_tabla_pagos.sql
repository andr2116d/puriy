-- Cada intento de cobro queda guardado aunque la compra venza, con la copia de lo que se cobraba. La
-- base no deja dos cobros en marcha de la misma compra, así dos pedidos a la vez cobran una sola vez.

-- +goose Up
CREATE TABLE pagos (
  id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  compra_id uuid NOT NULL,
  titular text NOT NULL CHECK (titular <> ''),
  salida_id bigint NOT NULL REFERENCES salidas,
  origen smallint NOT NULL CHECK (origen >= 1),
  destino smallint NOT NULL,
  monto_centimos integer NOT NULL CHECK (monto_centimos > 0),
  estado text NOT NULL CHECK (estado IN ('en_curso', 'aprobado', 'rechazado', 'en_revision', 'devuelto')),
  motivo text NOT NULL DEFAULT '',
  cargo_id text NOT NULL DEFAULT '',
  detalle jsonb NOT NULL,
  creado_en timestamptz NOT NULL DEFAULT now(),
  CHECK (destino > origen)
);

CREATE UNIQUE INDEX pago_en_marcha ON pagos (compra_id) WHERE estado IN ('en_curso', 'aprobado', 'en_revision');

-- +goose Down
DROP TABLE pagos;
