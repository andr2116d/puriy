-- Cada pasajero de una venta tiene su boleto, con el PDF en una ruta fija: si el evento llega dos
-- veces, el archivo se reescribe y la fila ya está, así el aviso de que el boleto está listo sale
-- una sola vez.

-- +goose Up
CREATE TABLE boletos (
  venta_id uuid NOT NULL REFERENCES ventas,
  asiento smallint NOT NULL CHECK (asiento >= 1),
  clave text NOT NULL CHECK (clave <> ''),
  generado_en timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (venta_id, asiento)
);

-- +goose Down
DROP TABLE boletos;
