-- +goose Up
CREATE TABLE terminales (
  id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
  nombre text NOT NULL UNIQUE CHECK (nombre <> ''),
  ciudad text NOT NULL CHECK (ciudad <> '')
);

-- +goose Down
DROP TABLE terminales;
