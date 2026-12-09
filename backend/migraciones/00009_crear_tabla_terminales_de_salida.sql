-- +goose Up
-- La ruta fija las ciudades y su orden; una salida puede embarcar o dejar pasajeros en otra
-- terminal de la misma ciudad. Aquí queda solo la terminal que reemplaza a la de la ruta.
CREATE TABLE terminales_de_salida (
  salida_id bigint NOT NULL REFERENCES salidas,
  orden smallint NOT NULL CHECK (orden >= 1),
  terminal_id bigint NOT NULL REFERENCES terminales,
  PRIMARY KEY (salida_id, orden)
);

-- +goose Down
DROP TABLE terminales_de_salida;
