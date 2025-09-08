DB_DEV=postgres://postgres:postgres@localhost:5432/todo_hello_dev?sslmode=disable
DB_TEST=postgres://postgres:postgres@localhost:5432/todo_hello_test?sslmode=disable

.PHONY: up down logs migrate-dev migrate-test reset-dev reset-test test

# start postgres in background
up:
	docker compose up -d db

# stop postgres
down:
	docker compose down

# tail postgres logs
logs:
	docker compose logs -f db

# run migrations
migrate-dev:
	goose -dir ./db/migrations postgres "$(DB_DEV)" up

migrate-test:
	goose -dir ./db/migrations postgres "$(DB_TEST)" up

# reset DB (drop all tables and rerun migrations)
reset-dev:
	goose -dir ./db/migrations postgres "$(DB_DEV)" reset

reset-test:
	goose -dir ./db/migrations postgres "$(DB_TEST)" reset

truncate-test:
	docker compose exec -T db psql -U postgres -d todo_hello_test \
	  -c "TRUNCATE tasks RESTART IDENTITY CASCADE;"

# run integration tests
test:
	DATABASE_URL_TEST=$(DB_TEST) go test -v ./routes/routes_test