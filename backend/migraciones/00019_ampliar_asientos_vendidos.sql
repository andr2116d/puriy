-- El asiento vendido guarda su venta, su precio y a quién lleva. La base impide venderlo dos veces o
-- que una persona viaje en dos asientos en tramos que se cruzan.

-- +goose Up
ALTER TABLE asientos_vendidos
  ADD COLUMN venta_id uuid REFERENCES ventas,
  ADD COLUMN precio_centimos integer CHECK (precio_centimos > 0),
  ADD COLUMN huella bytea,
  ADD COLUMN datos bytea,
  ADD CONSTRAINT asiento_vendido_una_vez EXCLUDE USING gist (
    salida_id WITH =, asiento WITH =, int4range(origen, destino) WITH &&
  ),
  ADD CONSTRAINT documento_vendido_una_vez EXCLUDE USING gist (
    salida_id WITH =, huella WITH =, int4range(origen, destino) WITH &&
  ) WHERE (huella IS NOT NULL);

-- +goose Down
ALTER TABLE asientos_vendidos
  DROP CONSTRAINT documento_vendido_una_vez,
  DROP CONSTRAINT asiento_vendido_una_vez,
  DROP COLUMN datos,
  DROP COLUMN huella,
  DROP COLUMN precio_centimos,
  DROP COLUMN venta_id;
