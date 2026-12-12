-- +goose Up
-- La búsqueda pide las salidas que están en camino durante un día, porque un bus que salió ayer de
-- Lima puede pasar hoy por Trujillo. El índice de bus_ocupado empieza por el bus y no sirve para eso.
CREATE INDEX salidas_en_camino ON salidas USING gist (tstzrange(sale_en, llega_en)) WHERE NOT cancelada;

-- +goose Down
DROP INDEX salidas_en_camino;
