-- +goose Up
-- El pasajero necesita saber a dónde ir a embarcar. Las terminales de antes quedan sin dirección
-- hasta que alguien la registre, y la web no muestra lo que está vacío.
ALTER TABLE terminales
  ADD COLUMN direccion text NOT NULL DEFAULT '',
  ADD COLUMN referencia text NOT NULL DEFAULT '';

-- +goose Down
ALTER TABLE terminales
  DROP COLUMN referencia,
  DROP COLUMN direccion;
