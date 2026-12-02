DATABASE_URL ?= postgres://pulse:pulse@localhost:5432/pulse?sslmode=disable&connect_timeout=5
export DATABASE_URL

.PHONY: up down run test

up:
	docker compose up -d --wait

down:
	docker compose down

run:
	go build -o bin/api ./cmd/api
	./bin/api

test:
	go test -race ./...a
