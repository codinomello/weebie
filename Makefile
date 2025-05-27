.PHONY: dev generate build test up down

dev: generate
	docker compose up -d --wait mongo
	go run ./cmd/server

generate:
	templ generate

build: generate
	go build -o bin/weebie ./cmd/server

test:
	go test ./...

up:
	docker compose up --build -d

down:
	docker compose down