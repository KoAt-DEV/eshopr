.PHONY: docker-up docker-down docker-restart docker-logs


build:
	@go build ./...

run:
	@go run ./...
	
lint:
	@golangci-lint run

test:
	@go test ./...

docker-up:
	@docker compose up --build

docker-down:
	@docker compose down -v

docker-restart:
	@docker compose down -v && docker compose up --build

docker-logs:
	@docker compose logs -f

d-up: docker-up
d-down: docker-down
d-restart: docker-restart
d-logs: docker-logs

include .env
export

migrate-up:
	@goose -dir migrations postgres "$(POSTGRES_URL)" up

migrate-down:
	@goose -dir migrations postgres "$(POSTGRES_URL)" down

migrate-status:
	@goose -dir migrations postgres "$(POSTGRES_URL)" status
