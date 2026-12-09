-- +goose Up
-- Cada cambio guarda aquí su evento en la misma transacción, así nunca queda un cambio sin evento
-- ni un evento sin cambio. Quien los publica marca publicado_en después de enviarlos.
CREATE TABLE eventos_por_publicar (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  tipo text NOT NULL CHECK (tipo <> ''),
  contenido jsonb NOT NULL,
  creado_en timestamptz NOT NULL DEFAULT now(),
  publicado_en timestamptz
);

CREATE INDEX eventos_pendientes ON eventos_por_publicar (id) WHERE publicado_en IS NULL;

-- +goose Down
DROP TABLE eventos_por_publicar;
