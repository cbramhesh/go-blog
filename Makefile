run:
	go run ./cmd/api/...

db-up:
	docker compose up -d

db-down:
	docker compose down

migrate-up:
	migrate -path ./db/migrations -database "${DATABASE_URL}" up

migrate-down:
	migrate -path ./db/migrations -database "${DATABASE_URL}" down 1

migrate-create:
	migrate create -ext sql -dir ./db/migrations -seq $(NAME)

test:
	go test ./... -v

test-coverage:
	go test ./... -coverprofile=covergae.out
	go tool cover -html=coverage.out

deps:
	go mod tidy

.PHONY: run db-up db-down migrate-up migrate-down migrate-create test test-coverage deps