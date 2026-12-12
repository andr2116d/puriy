-- El correo con los boletos y el comprobante de cada venta. La fila se anota antes de mandarlo, así
-- el mismo evento repetido no manda dos correos; si SES falla, la Lambda la borra y el reintento
-- lo vuelve a mandar.

-- +goose Up
CREATE TABLE correos_de_venta (
  venta_id uuid PRIMARY KEY REFERENCES ventas,
  enviado_en timestamptz NOT NULL
);

-- +goose Down
DROP TABLE correos_de_venta;
