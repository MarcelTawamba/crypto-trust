.PHONY: dev-api dev-web test test-api test-web build build-api build-web db-up db-down

dev-api:
	cd apps/api && SANDBOX_MODE=true go run ./cmd/api

dev-web:
	cd apps/web && npm run dev

test: test-api test-web

test-api:
	cd apps/api && go vet ./... && go test -v -race ./...

test-web:
	cd apps/web && npm run typecheck && npm test -- --run

build: build-api build-web

build-api:
	cd apps/api && go build -o bin/api ./cmd/api

build-web:
	cd apps/web && npm run build

db-up:
	docker compose up -d postgres

db-down:
	docker compose down
