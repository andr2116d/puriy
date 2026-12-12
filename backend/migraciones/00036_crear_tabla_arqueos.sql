-- +goose Up
-- Lo que se vendió y lo que se contó con cada medio de pago al cerrar una caja. Queda como estaba en
-- el cierre y la API no lo corrige: es la evidencia de una diferencia. Lo pagado en línea no pasa por
-- las manos del agente, por eso no se cuenta.
CREATE TABLE arqueos (
  caja_id uuid NOT NULL REFERENCES cajas,
  medio text NOT NULL CHECK (medio IN ('efectivo', 'tarjeta', 'yape')),
  vendido_centimos integer NOT NULL CHECK (vendido_centimos >= 0),
  contado_centimos integer NOT NULL CHECK (contado_centimos >= 0),
  PRIMARY KEY (caja_id, medio)
);
REVOKE UPDATE, DELETE ON arqueos FROM puriy_api;

-- +goose Down
DROP TABLE arqueos;
