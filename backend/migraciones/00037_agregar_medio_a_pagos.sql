-- +goose Up
-- Con qué se pagó. Los pagos de antes son todos de la pasarela.
ALTER TABLE pagos ADD COLUMN medio text NOT NULL DEFAULT 'en_linea'
  CHECK (medio IN ('efectivo', 'tarjeta', 'yape', 'en_linea'));

-- +goose Down
ALTER TABLE pagos DROP COLUMN medio;
