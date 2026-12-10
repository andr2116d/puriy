-- El contacto de quien compra y el comprobante que pide, cifrados. Quien compra puede no viajar.

-- +goose Up
CREATE TABLE contactos (
  compra_id uuid PRIMARY KEY REFERENCES compras ON DELETE CASCADE,
  datos bytea NOT NULL
);

-- +goose Down
DROP TABLE contactos;
