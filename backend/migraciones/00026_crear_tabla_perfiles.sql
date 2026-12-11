-- El pasajero con su cuenta confirmada. La huella única impide dos cuentas con el mismo documento,
-- también si el disparador de Cognito se repite.

-- +goose Up
CREATE TABLE perfiles (
  usuario uuid PRIMARY KEY,
  huella bytea NOT NULL UNIQUE,
  datos bytea NOT NULL,
  terminos_version text NOT NULL,
  terminos_aceptados_en timestamptz NOT NULL,
  confirmado_en timestamptz NOT NULL DEFAULT now()
);

-- +goose Down
DROP TABLE perfiles;
