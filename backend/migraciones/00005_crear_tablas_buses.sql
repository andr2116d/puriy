-- +goose Up
CREATE TABLE buses (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  placa text NOT NULL UNIQUE CHECK (placa ~ '^[A-Z0-9]{3}-[0-9]{3}$'),
  comodidades text[] NOT NULL DEFAULT '{}'
);

-- Cada piso tiene un solo tipo de asiento, y el número de pisos del bus es cuántos tiene aquí.
CREATE TABLE pisos (
  bus_id bigint NOT NULL REFERENCES buses ON DELETE CASCADE,
  numero smallint NOT NULL CHECK (numero BETWEEN 1 AND 2),
  tipo_asiento text NOT NULL CHECK (tipo_asiento <> ''),
  PRIMARY KEY (bus_id, numero)
);

-- La fila y la columna ubican cada asiento en el mapa de su piso.
CREATE TABLE asientos (
  bus_id bigint NOT NULL,
  numero smallint NOT NULL CHECK (numero >= 1),
  piso smallint NOT NULL,
  fila smallint NOT NULL CHECK (fila >= 1),
  columna smallint NOT NULL CHECK (columna BETWEEN 1 AND 5),
  PRIMARY KEY (bus_id, numero),
  UNIQUE (bus_id, piso, fila, columna),
  FOREIGN KEY (bus_id, piso) REFERENCES pisos ON DELETE CASCADE
);

-- La clave es la del original en el bucket de fotos; los tamaños publicados salen de ella.
CREATE TABLE fotos_bus (
  clave text PRIMARY KEY,
  bus_id bigint NOT NULL REFERENCES buses ON DELETE CASCADE,
  subida_en timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE fotos_bus;
DROP TABLE asientos;
DROP TABLE pisos;
DROP TABLE buses;
