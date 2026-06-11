APP=goapi

.PHONY: run test tidy docker-up docker-down migrate-up migrate-down

run:
	go run ./cmd/api

test:
	go test ./...

tidy:
	go mod tidy

docker-up:
	docker compose -f deployments/docker-compose.yml up -d

docker-down:
	docker compose -f deployments/docker-compose.yml down

migrate-up:
	migrate -path scripts -database "postgres://$${DB_USER}:$${DB_PASSWORD}@$${DB_HOST}:$${DB_PORT}/$${DB_NAME}?sslmode=$${DB_SSLMODE}" up

migrate-down:
	migrate -path scripts -database "postgres://$${DB_USER}:$${DB_PASSWORD}@$${DB_HOST}:$${DB_PORT}/$${DB_NAME}?sslmode=$${DB_SSLMODE}" down
