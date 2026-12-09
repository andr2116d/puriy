-- La API entra con este usuario y no con el administrador: puede leer y escribir filas, pero no
-- crear, cambiar ni borrar tablas. En AWS entra con un token de IAM, sin contraseña.

-- +goose Up
-- +goose StatementBegin
DO $$
BEGIN
  IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname = 'puriy_api') THEN
    CREATE ROLE puriy_api LOGIN;
  END IF;
END
$$;
-- +goose StatementEnd

GRANT rds_iam TO puriy_api;

-- Cada tabla y secuencia que creen las migraciones siguientes le da estos permisos sola, así
-- ninguna historia tiene que acordarse de hacerlo.
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO puriy_api;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT USAGE, SELECT ON SEQUENCES TO puriy_api;

-- +goose Down
ALTER DEFAULT PRIVILEGES IN SCHEMA public REVOKE USAGE, SELECT ON SEQUENCES FROM puriy_api;
ALTER DEFAULT PRIVILEGES IN SCHEMA public REVOKE SELECT, INSERT, UPDATE, DELETE ON TABLES FROM puriy_api;
DROP ROLE puriy_api;
