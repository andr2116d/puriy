-- +goose Up
-- El correo que avisa una anulación. Se anota antes de mandarlo, igual que el de la venta, así un
-- evento repetido no manda dos; si SES falla, la Lambda borra la fila y el reintento lo manda otra vez.
CREATE TABLE correos_de_anulacion (
  venta_id uuid PRIMARY KEY REFERENCES anulaciones (venta_id),
  enviado_en timestamptz NOT NULL
);

-- +goose Down
DROP TABLE correos_de_anulacion;
