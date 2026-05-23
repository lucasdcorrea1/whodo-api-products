# whodo-api-products

[![Go](https://img.shields.io/badge/Go-1.22-00ADD8?logo=go&logoColor=white)](https://go.dev/)
[![Docker](https://img.shields.io/badge/Docker-ready-2496ED?logo=docker&logoColor=white)](https://www.docker.com/)
[![License](https://img.shields.io/badge/license-MIT-green.svg)](LICENSE)

Products catalog microservice for the **Whodo** SaaS platform. Owns the product domain — SKUs, categories, attributes, and pricing — and exposes the APIs consumed by the e-commerce front-end and the stock/orders services.

> Part of the [Whodo](https://whodo.com.br/) microservices suite.

## Architecture

```
.
├── cmd/                  # Service entry point
├── docs/                 # API docs / OpenAPI specs
├── internal/
│   ├── app/              # Composition root
│   ├── application/      # Use case orchestrators
│   ├── domain/           # Domain entities and contracts
│   ├── infra/            # Infrastructure adapters
│   ├── interfaces/       # Inbound adapters (HTTP, MQ)
│   ├── persistence/      # Repository implementations
│   └── presentation/     # Request/response shaping
├── scripts/              # Operational helpers
├── Dockerfile            # Container build
├── Procfile              # Process definition
└── .gitlab-ci.yml        # GitLab CI pipeline
```

## Requirements

- [Go](https://go.dev/dl/) **1.22+**
- A running Postgres instance

## Getting started

```bash
git clone https://github.com/lucasdcorrea1/whodo-api-products.git
cd whodo-api-products
cp .env.example .env  # if available
go run ./cmd
```

## Environment variables

```env
DB_DSN=host=localhost user=postgres password=postgres dbname=whodo_products port=5432 sslmode=disable
HTTP_PORT=8080
AUTH_API_URL=https://api.example.com/auth
```

## Docker

```bash
docker build \
  --build-arg GITLAB_USERNAME=$GITLAB_USERNAME \
  --build-arg GITLAB_TOKEN=$GITLAB_TOKEN \
  -t whodo-api-products .

docker run -p 8080:8080 --env-file .env whodo-api-products
```

## Author

**Lucas Damas Correa**
- GitHub: [@lucasdcorrea1](https://github.com/lucasdcorrea1)
- LinkedIn: [lucas-damas](https://www.linkedin.com/in/lucas-damas/)
