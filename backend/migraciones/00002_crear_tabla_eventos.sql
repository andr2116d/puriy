-- Cada cambio importante guarda aquí su evento en la misma transacción, y el trabajador del núcleo
-- lo publica después en SNS. Así nunca hay una venta sin evento ni un evento sin venta.
-- orden fija el orden de publicación; id deduplica el mensaje en SNS FIFO si se publica dos veces.

-- +goose Up
CREATE TABLE eventos (
  orden        bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  id           uuid NOT NULL DEFAULT uuidv7() UNIQUE,
  tema         text NOT NULL,
  tipo         text NOT NULL,
  grupo        text NOT NULL,
  datos        jsonb NOT NULL,
  creado_en    timestamptz NOT NULL DEFAULT now(),
  publicado_en timestamptz
);

-- El trabajador solo busca los que faltan publicar, que son pocos aunque la tabla crezca.
CREATE INDEX eventos_por_publicar ON eventos (orden) WHERE publicado_en IS NULL;

-- +goose Down
DROP TABLE eventos;
