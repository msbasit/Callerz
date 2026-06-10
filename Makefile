.PHONY: dev backend frontend build up down logs tidy

dev: backend frontend

backend:
	cd backend && go run ./cmd/server

frontend:
	cd frontend && npm run dev

build:
	cd frontend && npm install && npm run build
	cd backend && go build -o bin/callerz ./cmd/server

up: build
	docker compose up -d

down:
	docker compose down

logs:
	docker compose logs -f callerz

tidy:
	cd backend && go mod tidy

test:
	cd backend && go test ./...
