-- +goose Up
-- El panel del pasajero, su resumen y sus pasajeros frecuentes leen las ventas de una sola cuenta, de
-- la más nueva a la más vieja. Sin este índice recorren las ventas de todas las cuentas.
CREATE INDEX ventas_por_titular ON ventas (titular, creado_en DESC);

-- +goose Down
DROP INDEX ventas_por_titular;
