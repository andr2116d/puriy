-- El comprobante electrónico de cada venta. Nace «en emisión» con su número ya reservado y pasa a
-- «emitido» cuando el proveedor lo acepta y sus archivos quedan en S3. La base impide que una venta
-- tenga dos comprobantes, aunque el evento llegue dos veces, y que una serie repita un número.

-- +goose Up
CREATE TABLE comprobantes (
  id uuid PRIMARY KEY DEFAULT uuidv7(),
  venta_id uuid NOT NULL REFERENCES ventas,
  tipo text NOT NULL CHECK (tipo IN ('boleta', 'factura', 'nota_credito')),
  serie text NOT NULL REFERENCES series,
  numero integer NOT NULL CHECK (numero >= 1),
  estado text NOT NULL DEFAULT 'en_emision' CHECK (estado IN ('en_emision', 'emitido')),
  pdf text NOT NULL DEFAULT '',
  xml text NOT NULL DEFAULT '',
  constancia text NOT NULL DEFAULT '',
  creado_en timestamptz NOT NULL DEFAULT now(),
  emitido_en timestamptz,
  UNIQUE (serie, numero),
  CHECK ((estado = 'emitido') = (emitido_en IS NOT NULL)),
  CHECK (estado = 'en_emision' OR (pdf <> '' AND xml <> '' AND constancia <> ''))
);

CREATE UNIQUE INDEX un_comprobante_por_venta ON comprobantes (venta_id) WHERE tipo <> 'nota_credito';
CREATE UNIQUE INDEX una_nota_por_venta ON comprobantes (venta_id) WHERE tipo = 'nota_credito';

-- Un comprobante emitido no se borra: se anula con su nota de crédito.
REVOKE DELETE ON comprobantes FROM puriy_api;

-- +goose Down
DROP TABLE comprobantes;
