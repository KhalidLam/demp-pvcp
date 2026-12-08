TEST_DATABASE_URL ?= postgres://app:app@localhost:5432/residences?sslmode=disable

.PHONY: up down test test-unit cover

## up: start the database and the API (the one command)
up:
	docker compose up --build

## down: stop everything and delete the database volume
down:
	docker compose down -v

## test: run all tests (unit + integration) against the docker compose Postgres
test:
	docker compose up -d --wait db
	TEST_DATABASE_URL="$(TEST_DATABASE_URL)" go test ./... -cover

## test-unit: run only the tests that need no database
test-unit:
	go test ./... -cover

## cover: coverage report per function
cover:
	docker compose up -d --wait db
	TEST_DATABASE_URL="$(TEST_DATABASE_URL)" go test ./... -coverpkg=./internal/... -coverprofile=cover.out
	go tool cover -func=cover.out | tail -1

## seed-large: add ~100k generated residences to the dev database (re-runnable)
seed-large:
	docker compose up -d --wait db
	docker compose exec -T db psql -U app -d residences -v ON_ERROR_STOP=1 < db/perf/large_seed.sql
