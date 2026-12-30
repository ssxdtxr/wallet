include .env
export

db-up:
	docker compose up -d --wait

db-down:
	docker compose down

migrate-up:
	goose -dir migrations postgres "${DATABASE_URL}" up

run:
	go run ./cmd/api