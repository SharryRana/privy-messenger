.PHONY: run build test test-race fmt vet lint \
        migrate-up migrate-down migrate-create \
        docker-up docker-down generate

DATABASE_URL ?= postgres://postgres:postgres@localhost:5432/privatemessenger?sslmode=disable

## ── Development ──────────────────────────────────────────────────────────────

run:
	go run ./cmd/api

build:
	@mkdir -p bin
	go build -trimpath -ldflags="-s -w" -o bin/api    ./cmd/api
	go build -trimpath -ldflags="-s -w" -o bin/worker ./cmd/worker

## ── Quality ──────────────────────────────────────────────────────────────────

test:
	go test ./...

test-race:
	go test -race ./...

fmt:
	gofmt -w .

vet:
	go vet ./...

lint:
	@which golangci-lint > /dev/null 2>&1 || \
		(echo "golangci-lint not installed: https://golangci-lint.run/usage/install/" && exit 1)
	golangci-lint run ./...

## ── Migrations ───────────────────────────────────────────────────────────────

_check_migrate:
	@which migrate > /dev/null 2>&1 || \
		(echo "migrate CLI not installed. Run:" && \
		 echo "  go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest" && \
		 exit 1)

migrate-up: _check_migrate
	migrate -path ./migrations -database "$(DATABASE_URL)" up

migrate-down: _check_migrate
	migrate -path ./migrations -database "$(DATABASE_URL)" down 1

migrate-create: _check_migrate
	@test -n "$(name)" || (echo "Usage: make migrate-create name=<migration_name>" && exit 1)
	migrate create -ext sql -dir ./migrations -seq $(name)

## ── Docker ───────────────────────────────────────────────────────────────────

docker-up:
	docker compose up -d

docker-down:
	docker compose down

## ── Code generation ──────────────────────────────────────────────────────────

generate:
	go generate ./...
