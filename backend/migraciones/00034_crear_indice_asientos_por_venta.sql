-- +goose Up
-- Cada viaje del panel lee los asientos de su venta. Los índices que hay empiezan por la salida y no
-- sirven para buscar por venta.
CREATE INDEX asientos_vendidos_por_venta ON asientos_vendidos (venta_id);

-- +goose Down
DROP INDEX asientos_vendidos_por_venta;
