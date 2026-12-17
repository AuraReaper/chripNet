DATABASE_URL ?= postgres://chirpNet:chirpNet@localhost:5432/chirpNet?sslmode=disable&connect_timeout=5
export DATABASE_URL

.PHONY: up down run test

up:
	docker compose up -d --wait

down:
	docker compose down

run:
	go mod tidy
	go build -o bin/api ./cmd/api
	./bin/api 2>&1 | jq

test:
	go test -race ./...
