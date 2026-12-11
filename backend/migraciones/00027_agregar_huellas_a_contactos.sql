-- Con la huella del correo y del documento de quien compra se cuentan sus compras en curso sin
-- descifrar ningún contacto, aunque compre sin cuenta y desde otro navegador.

-- +goose Up
ALTER TABLE contactos
  ADD COLUMN huella_correo bytea,
  ADD COLUMN huella_documento bytea;

CREATE INDEX contactos_huella_correo ON contactos (huella_correo);
CREATE INDEX contactos_huella_documento ON contactos (huella_documento);

-- +goose Down
DROP INDEX contactos_huella_documento;
DROP INDEX contactos_huella_correo;

ALTER TABLE contactos
  DROP COLUMN huella_documento,
  DROP COLUMN huella_correo;
