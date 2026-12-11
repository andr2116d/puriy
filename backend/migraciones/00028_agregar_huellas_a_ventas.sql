-- La venta guarda las huellas del contacto: con ellas quien compró sin cuenta encuentra su compra, y
-- al crear su cuenta sus compras pasan a ella sin leer ningún dato personal.

-- +goose Up
ALTER TABLE ventas
  ADD COLUMN huella_correo bytea,
  ADD COLUMN huella_documento bytea;

CREATE INDEX ventas_huellas_contacto ON ventas (huella_correo, huella_documento);

-- +goose Down
DROP INDEX ventas_huellas_contacto;

ALTER TABLE ventas
  DROP COLUMN huella_documento,
  DROP COLUMN huella_correo;
