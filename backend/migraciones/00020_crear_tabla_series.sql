-- Cada serie de comprobantes guarda el último número que usó. Quien emite sube el contador en la
-- misma transacción que guarda su comprobante, así dos emisiones a la vez nunca toman el mismo
-- número ni dejan saltos. SUNAT acepta hasta ocho cifras por serie.

-- +goose Up
CREATE TABLE series (
  serie text PRIMARY KEY CHECK (serie ~ '^[BF][A-Z0-9]{3}$'),
  ultimo integer NOT NULL DEFAULT 0 CHECK (ultimo BETWEEN 0 AND 99999999)
);

INSERT INTO series (serie) VALUES ('B001'), ('F001');

-- Una serie nueva se registra antes ante SUNAT, así que la crea una migración y no la API.
REVOKE INSERT, DELETE ON series FROM puriy_api;

-- +goose Down
DROP TABLE series;
