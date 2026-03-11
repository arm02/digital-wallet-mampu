# Setup Guide

## Prerequisites

- [Go 1.25+](https://go.dev/dl/)
- [Docker & Docker Compose](https://docs.docker.com/get-docker/)
- [PostgreSQL 16](https://www.postgresql.org/download/) (for local development)
- [Redis 7](https://redis.io/download/) (for local development)

## Option 1: Docker (Recommended)

The fastest way to get started:

```bash
# Start all services (using Makefile)
make docker-up

# Or using raw command
docker-compose up -d --build

# Verify services are running
docker-compose ps

# Check logs
docker-compose logs -f app

# Stop all services (using Makefile)
make docker-down
```

Docker handles the database, Redis, migrations, and app startup automatically.

## Option 2: Local Development

### 1. Install Dependencies

```bash
go mod download
```

### 2. Configure Environment

```bash
cp .env.example .env
# Edit .env with your local PostgreSQL and Redis settings
```

### 3. Start PostgreSQL & Redis

```bash
# Using Docker for databases only
docker run -d --name wallet-postgres \
  -e POSTGRES_USER=postgres \
  -e POSTGRES_PASSWORD=postgres \
  -e POSTGRES_DB=digital_wallet \
  -p 5432:5432 \
  postgres:16-alpine

docker run -d --name wallet-redis \
  -p 6379:6379 \
  redis:7-alpine
```

### 4. Run Migrations

```bash
make migrate
make seed
```

### 5. Start Server

```bash
make run
```

The server starts on `http://localhost:8080`.

## Database Migration

Migration files are located in `internal/repo/pg/migrations/`:

| File | Description |
|------|-------------|
| `000001_init.up.sql` | Creates tables + indexes |
| `000001_init.down.sql` | Drops all tables |
| `000002_seed.up.sql` | Seeds test user + wallet |
| `000002_seed.down.sql` | Removes seed data |

```bash
make migrate       # Run migrations
make seed          # Seed test data
make migrate-down  # Rollback migrations
```

## Swagger Documentation

### Generate Swagger docs

```bash
# Install swag CLI
go install github.com/swaggo/swag/cmd/swag@latest

# Generate docs
make swagger
```

> [!TIP]
> If you encounter compilation errors like `unknown field LeftDelim` after generating docs, ensure your `go.mod` has `github.com/swaggo/swag` v1.16.0 or higher.

### Access Swagger UI

After starting the server, visit:

```
http://localhost:8080/swagger/index.html
```

## Testing

```bash
# Run all tests (using Makefile)
make test
```

## Health Check

```bash
curl http://localhost:8080/health
# {"status":"ok"}
```
