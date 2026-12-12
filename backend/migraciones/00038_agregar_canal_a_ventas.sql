-- +goose Up
-- Por dónde se vendió. Una venta de un agente dice además de qué caja salió, y con ella el agente y
-- la terminal; una de la web no tiene caja.
ALTER TABLE ventas
  ADD COLUMN canal text NOT NULL DEFAULT 'web' CHECK (canal IN ('web', 'terminal', 'telefono')),
  ADD COLUMN caja_id uuid REFERENCES cajas,
  ADD CONSTRAINT venta_de_agente_con_caja CHECK ((canal = 'web') = (caja_id IS NULL));
CREATE INDEX ventas_por_caja ON ventas (caja_id) WHERE caja_id IS NOT NULL;

-- +goose Down
DROP INDEX ventas_por_caja;
ALTER TABLE ventas
  DROP CONSTRAINT venta_de_agente_con_caja,
  DROP COLUMN caja_id,
  DROP COLUMN canal;
