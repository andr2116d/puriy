-- +goose Up
-- La conciliación busca cada 5 minutos los pagos que siguen en curso o en revisión, por su antigüedad.
-- Son pocos entre todos los pagos, así el índice queda chico aunque haya años de ventas.
CREATE INDEX pagos_sin_resolver ON pagos (creado_en) WHERE estado IN ('en_curso', 'en_revision');

-- +goose Down
DROP INDEX pagos_sin_resolver;
