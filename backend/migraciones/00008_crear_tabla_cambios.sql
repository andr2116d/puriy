-- +goose Up
-- Quién cambió qué y cuándo. La API solo agrega filas: no puede corregir ni borrar un cambio ya
-- registrado, así el registro sirve aunque alguien tome el control de la API.
CREATE TABLE cambios (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  entidad text NOT NULL CHECK (entidad <> ''),
  entidad_id bigint NOT NULL,
  accion text NOT NULL CHECK (accion <> ''),
  hecho_por text NOT NULL CHECK (hecho_por <> ''),
  hecho_en timestamptz NOT NULL DEFAULT now(),
  detalle jsonb NOT NULL DEFAULT '{}'
);

CREATE INDEX cambios_entidad ON cambios (entidad, entidad_id);

REVOKE UPDATE, DELETE ON cambios FROM puriy_api;

-- +goose Down
DROP TABLE cambios;
