-- +goose Up
-- La caja de un turno: quién vende, en qué terminal y con cuánto efectivo empezó. Toda venta de un
-- agente sale de una caja, así cada una dice su agente y su terminal sin repetirlos. La base impide
-- que un agente tenga dos abiertas, aunque la abra a la vez desde dos computadoras.
CREATE TABLE cajas (
  id uuid PRIMARY KEY DEFAULT uuidv7(),
  agente text NOT NULL CHECK (agente <> ''),
  terminal_id bigint NOT NULL REFERENCES terminales,
  inicial_centimos integer NOT NULL CHECK (inicial_centimos >= 0),
  abierta_en timestamptz NOT NULL DEFAULT now(),
  cerrada_en timestamptz CHECK (cerrada_en >= abierta_en)
);
CREATE UNIQUE INDEX una_caja_abierta ON cajas (agente) WHERE cerrada_en IS NULL;

-- De una caja abierta solo cambia su cierre: quién vendió, dónde y con cuánto empezó ya no se corrige.
REVOKE UPDATE, DELETE ON cajas FROM puriy_api;
GRANT UPDATE (cerrada_en) ON cajas TO puriy_api;

-- +goose Down
DROP TABLE cajas;
