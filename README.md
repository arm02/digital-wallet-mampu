# Digital Wallet Service

A production-grade Golang backend service for a Digital Wallet system built with Clean Architecture principles.

## Features

- **Withdraw API** — Deduct balance with idempotency, concurrency safety, and atomic transactions
- **Balance Inquiry API** — Redis-cached balance lookups for high throughput
- **Clean Architecture** — Domain, Usecase, Repository, and Delivery layers
- **PostgreSQL** — Persistent storage with `SELECT FOR UPDATE` locking
- **Redis** — Caching, idempotency keys, and token-bucket rate limiting
- **Security** — API key authentication and rate limiting middleware
- **Observability** — Structured logging (zerolog), health checks, graceful shutdown
- **Docker** — Full containerized setup with docker-compose
- **Swagger** — Auto-generated API documentation

## Quick Start

```bash
# Clone and start with Docker
docker-compose up -d --build

# Or run locally (requires PostgreSQL & Redis running)
cp .env.example .env
make migrate
make seed
make run
```

## API Endpoints

| Method | Endpoint             | Description              |
|--------|---------------------|--------------------------|
| POST   | `/wallet/withdraw`   | Withdraw from wallet     |
| GET    | `/wallet/balance`    | Get wallet balance       |
| GET    | `/health`            | Health check             |
| GET    | `/swagger/index.html`| Swagger documentation    |

## Documentation

- [System Design](docs/system-design.md) — Architecture, data flow, concurrency
- [Setup Guide](docs/setup.md) — Installation and configuration
- [API Reference](docs/api.md) — Endpoints, request/response, errors

## Make Commands

```bash
make run          # Run locally
make build        # Build binary
make test         # Run tests
make migrate      # Run migrations
make seed         # Seed test data
make swagger      # Generate Swagger docs
make docker-up    # Start Docker containers
make docker-down  # Stop Docker containers
make lint         # Run linter
```

## Tech Stack

| Component     | Technology            |
|--------------|----------------------|
| Language      | Go 1.25+             |
| Framework     | Gin                  |
| Database      | PostgreSQL 16        |
| Cache         | Redis 7              |
| Logger        | zerolog              |
| Docs          | swaggo/swag          |
| Testing       | testify              |
