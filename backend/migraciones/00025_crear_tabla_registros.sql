-- Quien creó su cuenta y todavía no confirma el correo. Los datos llegan cifrados; la huella del
-- documento no es única aquí, porque alguien puede escribir un documento ajeno y no confirmar nunca.

-- +goose Up
CREATE TABLE registros (
  usuario uuid PRIMARY KEY,
  huella bytea NOT NULL,
  datos bytea NOT NULL,
  terminos_version text NOT NULL,
  terminos_aceptados_en timestamptz NOT NULL,
  creado_en timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE registros;
