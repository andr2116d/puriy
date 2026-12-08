# Puriy

Plataforma de venta de pasajes de bus interprovincial, pensada para que un mismo asiento no se venda dos veces aunque se compre al mismo tiempo desde la web, la terminal o por teléfono. El backend y las lambdas están en Go, el frontend en Vue y la infraestructura en AWS con Terraform.

## Requisitos

- Docker
- Node.js 24
- Go 1.27
- Terraform 1.17, TFLint y golangci-lint, para el lint completo
- Token de [LocalStack](https://app.localstack.cloud) con licencia de pago, que simula AWS en local con Cognito, AppSync y los demás servicios que usa Puriy

## Levantar en local

```sh
cp .env.example .env
npm install
npm run dev
```

El token de LocalStack va en `.env`. `npm run dev` levanta PostgreSQL, aplica las migraciones, inicia LocalStack con la infraestructura local y construye la API, igual que en AWS. El frontend queda en http://localhost:5173 y la API responde en http://localhost:8080/api/salud.

`npm run parar` detiene todo.

## Base de datos local

PostgreSQL tiene dos usuarios, igual que en AWS. `puriy` es el dueño de las tablas y con él corren las migraciones. `puriy_api`, con contraseña `puriy_api`, es el que usa la API: puede leer y escribir filas, pero no crear, cambiar ni borrar tablas. En AWS ese mismo usuario entra con un token de IAM en lugar de contraseña.

PostgreSQL crea esos usuarios solo la primera vez, cuando su volumen está vacío. Si el volumen es de antes de que existieran, las migraciones fallan porque falta el rol `rds_iam`; en ese caso se recrea todo con `docker compose down -v` y `npm run dev`. Ese comando borra también los datos de LocalStack y el estado de la infraestructura local, que se vuelven a crear al levantar.

## Iniciar sesión en local

Cognito de LocalStack arranca sin cuentas, así que para entrar en `http://localhost:5173/iniciar-sesion` primero se crea una. Con la contraseña marcada como permanente, Cognito no pide cambiarla al entrar:

```sh
docker compose exec localstack awslocal cognito-idp admin-create-user --region sa-east-1 \
  --user-pool-id sa-east-1_PasajerosLocal --username ana@puriy.pe --message-action SUPPRESS
docker compose exec localstack awslocal cognito-idp admin-set-user-password --region sa-east-1 \
  --user-pool-id sa-east-1_PasajerosLocal --username ana@puriy.pe --password 'Puriy2026' --permanent
```

Una cuenta del personal se crea igual, pero en `sa-east-1_PersonalLocal`, y su rol sale del grupo donde se agrega (`agente-ventas`, `agente-embarque`, `supervisor` o `administracion`) con `admin-add-user-to-group`. El personal además entra con el código de una aplicación autenticadora, aunque LocalStack no deja registrarla desde la pantalla de inicio de sesión como sí lo hace AWS.

## Verificar

```sh
npm run lint
npm run test
npm run build
```

Son los mismos chequeos que corre GitHub en cada PR.

GitHub además revisa la infraestructura con Checkov, junto con las revisiones propias de Puriy que están en `.github/checkov`, como la que impide que un permiso del pipeline le ponga la etiqueta de su entorno a lo de otro. Para correrlo igual en local:

```sh
docker run --rm -v "$PWD:/repo" -w /repo bridgecrew/checkov:3.4.14 \
  -d infra --framework terraform --external-checks-dir .github/checkov --compact --quiet
```
