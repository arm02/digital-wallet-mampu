.PHONY: run build test migrate seed swagger docker-up docker-down clean

APP=digital-wallet
MIGRATION_DIR=./internal/repo/pg/migrations
DB_DSN=postgres://postgres:postgres@localhost:5432/digital_wallet?sslmode=disable

run:
	go run ./cmd/server

build:
	CGO_ENABLED=0 go build -ldflags="-w -s" -o bin/$(APP) ./cmd/server

test:
	go test -v -race -cover ./...

migrate:
	psql "$(DB_DSN)" -f $(MIGRATION_DIR)/000001_init.up.sql

seed:
	psql "$(DB_DSN)" -f $(MIGRATION_DIR)/000002_seed.up.sql

migrate-down:
	psql "$(DB_DSN)" -f $(MIGRATION_DIR)/000001_init.down.sql

swagger:
	swag init -g cmd/server/main.go -o docs

docker-up:
	docker-compose up -d --build

docker-down:
	docker-compose down

clean:
	rm -rf bin/ docs/docs.go docs/swagger.json docs/swagger.yaml
