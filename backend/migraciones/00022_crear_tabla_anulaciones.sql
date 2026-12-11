-- El registro de cada venta anulada: quién la anuló, cuándo y por qué. La base impide que una venta
-- se anule dos veces (aunque dos supervisores lo intenten a la vez), que falte el motivo o el
-- responsable, y que la API corrija o borre una anulación ya registrada.

-- +goose Up
CREATE TABLE anulaciones (
  id uuid PRIMARY KEY DEFAULT uuidv7(),
  venta_id uuid NOT NULL UNIQUE REFERENCES ventas,
  motivo text NOT NULL CHECK (btrim(motivo) <> ''),
  hecho_por text NOT NULL CHECK (hecho_por <> ''),
  hecho_en timestamptz NOT NULL DEFAULT now()
);

-- Una anulación no se corrige ni se borra: es la evidencia de quién devolvió el dinero y por qué.
REVOKE UPDATE, DELETE ON anulaciones FROM puriy_api;

-- +goose Down
DROP TABLE anulaciones;