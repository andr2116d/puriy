-- PostgreSQL corre este archivo una sola vez, cuando el volumen de datos está vacío.
-- En RDS el rol rds_iam ya existe y quien lo tiene entra con un token de IAM; aquí no hace nada,
-- así la migración que da ese rol corre igual en los dos lados. Como en local no hay IAM, el
-- usuario de la API entra con una contraseña que solo sirve en esta máquina.
CREATE ROLE rds_iam NOLOGIN;
CREATE ROLE puriy_api LOGIN PASSWORD 'puriy_api';
