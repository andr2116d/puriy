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

## Verificar

```sh
npm run lint
npm run test
npm run build
```

Son los mismos chequeos que corre GitHub en cada PR.
