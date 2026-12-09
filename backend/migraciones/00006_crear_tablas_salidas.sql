-- +goose Up
CREATE EXTENSION IF NOT EXISTS btree_gist;

-- La base impide que un bus esté en dos salidas que se cruzan, así dos personas que programan a la
-- vez no lo logran, y una tanda de salidas repetidas falla entera si una sola choca.
CREATE TABLE salidas (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  ruta_id bigint NOT NULL REFERENCES rutas,
  bus_id bigint NOT NULL REFERENCES buses,
  sale_en timestamptz NOT NULL,
  llega_en timestamptz NOT NULL,
  cancelada boolean NOT NULL DEFAULT false,
  CHECK (llega_en > sale_en),
  CONSTRAINT bus_ocupado EXCLUDE USING gist (bus_id WITH =, tstzrange(sale_en, llega_en) WITH &&) WHERE (NOT cancelada)
);

-- Origen y destino son el orden de sus paradas en la ruta: cada par tiene su propio precio, que no
-- es la suma de los tramos que cruza.
CREATE TABLE tarifas (
  salida_id bigint NOT NULL REFERENCES salidas ON DELETE CASCADE,
  origen smallint NOT NULL CHECK (origen >= 1),
  destino smallint NOT NULL,
  tipo_asiento text NOT NULL CHECK (tipo_asiento <> ''),
  precio_centimos integer NOT NULL CHECK (precio_centimos > 0),
  PRIMARY KEY (salida_id, origen, destino, tipo_asiento),
  CHECK (destino > origen)
);

-- +goose Down
DROP TABLE tarifas;
DROP TABLE salidas;
DROP EXTENSION IF EXISTS btree_gist;
