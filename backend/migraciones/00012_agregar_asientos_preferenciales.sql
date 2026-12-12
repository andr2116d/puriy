-- La primera fila del primer piso queda junto a la puerta, sin escaleras: es la preferencial para
-- personas con discapacidad, gestantes y adultos mayores.

-- +goose Up
ALTER TABLE asientos ADD COLUMN preferencial boolean NOT NULL GENERATED ALWAYS AS (piso = 1 AND fila = 1) STORED;

-- +goose Down
ALTER TABLE asientos DROP COLUMN preferencial;
