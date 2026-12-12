-- +goose Up
-- El enlace que un agente mandó a quien compra por teléfono. Dice de qué caja es esa venta cuando el
-- cliente paga. La compra se borra al venderse o al vencer, por eso no es una referencia: el enlace
-- queda para que el agente vea si le pagaron.
CREATE TABLE enlaces_de_pago (
  compra_id uuid PRIMARY KEY,
  caja_id uuid NOT NULL REFERENCES cajas,
  monto_centimos integer NOT NULL CHECK (monto_centimos > 0),
  vence_en timestamptz NOT NULL,
  creado_en timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX enlaces_por_caja ON enlaces_de_pago (caja_id, creado_en DESC);
REVOKE UPDATE, DELETE ON enlaces_de_pago FROM puriy_api;

-- +goose Down
DROP TABLE enlaces_de_pago;
