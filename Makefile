.PHONY: build run test migrate-up migrate-down

build:
	@go build -o bin/api ./cmd/api

run: build
	@./bin/api

migrate-up: 
	@go run ./cmd/migrate up

migrate-down:
	@go run ./cmd/migrate down

test:
	@go test -race ./...