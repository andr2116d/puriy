-- +goose Up
CREATE TABLE rutas (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  nombre text NOT NULL UNIQUE CHECK (nombre <> '')
);

-- Cada parada guarda los minutos que se tarda desde la anterior; la primera no tiene anterior.
CREATE TABLE paradas (
  ruta_id bigint NOT NULL REFERENCES rutas ON DELETE CASCADE,
  orden smallint NOT NULL CHECK (orden >= 1),
  terminal_id bigint NOT NULL REFERENCES terminales,
  minutos_desde_anterior integer NOT NULL,
  PRIMARY KEY (ruta_id, orden),
  UNIQUE (ruta_id, terminal_id),
  CHECK ((orden = 1 AND minutos_desde_anterior = 0) OR (orden > 1 AND minutos_desde_anterior > 0))
);

-- +goose Down
DROP TABLE paradas;
DROP TABLE rutas;
