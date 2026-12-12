-- +goose Up
-- Lo que la caja devolvió de ventas de otros turnos. Sin este monto, el cierre guardado mostraría un
-- faltante que en realidad es dinero que volvió a un pasajero.
ALTER TABLE arqueos ADD COLUMN devuelto_centimos integer NOT NULL DEFAULT 0 CHECK (devuelto_centimos >= 0);

-- +goose Down
ALTER TABLE arqueos DROP COLUMN devuelto_centimos;
