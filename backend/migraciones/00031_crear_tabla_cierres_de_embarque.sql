-- El cierre del embarque de cada salida. Una salida se cierra una sola vez y desde entonces nadie más
-- embarca, así el manifiesto lista a todos los que subieron. manifiesto_en queda vacío hasta que el
-- PDF se guarda: si falla, la siguiente vuelta lo vuelve a intentar sin volver a cerrar.

-- +goose Up
CREATE TABLE cierres_de_embarque (
  salida_id bigint PRIMARY KEY REFERENCES salidas,
  cerrado_en timestamptz NOT NULL,
  manifiesto_en timestamptz CHECK (manifiesto_en >= cerrado_en)
);

-- El manifiesto pendiente se busca entre pocos cierres, aunque haya años de salidas cerradas.
CREATE INDEX cierres_sin_manifiesto ON cierres_de_embarque (cerrado_en) WHERE manifiesto_en IS NULL;

-- La hora del cierre es la evidencia de hasta cuándo se pudo embarcar: solo se anota el manifiesto.
REVOKE UPDATE, DELETE ON cierres_de_embarque FROM puriy_api;
GRANT UPDATE (manifiesto_en) ON cierres_de_embarque TO puriy_api;

-- +goose Down
DROP TABLE cierres_de_embarque;
