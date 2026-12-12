-- Cada boleto (una venta y su asiento) embarca una sola vez: la clave primaria hace que, si dos
-- agentes escanean el mismo QR a la vez, solo uno lo registre. La API no corrige ni borra un
-- embarque: es la evidencia de quién subió al bus y cuándo.

-- +goose Up
CREATE TABLE embarques (
  venta_id uuid NOT NULL REFERENCES ventas,
  asiento smallint NOT NULL CHECK (asiento >= 1),
  salida_id bigint NOT NULL REFERENCES salidas,
  embarcado_en timestamptz NOT NULL DEFAULT now(),
  hecho_por text NOT NULL CHECK (hecho_por <> ''),
  PRIMARY KEY (venta_id, asiento)
);

CREATE INDEX embarques_salida ON embarques (salida_id);

REVOKE UPDATE, DELETE ON embarques FROM puriy_api;

-- +goose Down
DROP TABLE embarques;