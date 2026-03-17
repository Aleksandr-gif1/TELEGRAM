.PHONY: build run test clean migrate docker

# Build
build:
	go build -o bin/api ./cmd/api
	go build -o bin/ws ./cmd/ws
	go build -o bin/worker ./cmd/worker

# Run
run-api:
	go run ./cmd/api

run-ws:
	go run ./cmd/ws

run-worker:
	go run ./cmd/worker

# Test
test:
	go test -v ./...

test-coverage:
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

# Clean
clean:
	rm -rf bin/
	rm -f coverage.out coverage.html

# Dependencies
deps:
	go mod download
	go mod tidy

# Lint
lint:
	golangci-lint run

# Docker
docker-build:
	docker-compose build

docker-up:
	docker-compose up -d

docker-down:
	docker-compose down

# Migrations
migrate-create:
	migrate create -ext sql -dir migrations -seq $(name)

migrate-up:
	migrate -path migrations -database "$(DB_URL)" up

migrate-down:
	migrate -path migrations -database "$(DB_URL)" down

# Generate
generate:
	go generate ./...
