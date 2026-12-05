# Local development. The API reads DATABASE_URL and REDIS_URL from the environment.
DATABASE_URL ?= postgres://twitter:twitter@localhost:5433/twitter?sslmode=disable&connect_timeout=5
REDIS_URL ?= redis://localhost:6380/0

export DATABASE_URL REDIS_URL

.PHONY: up down run test

# start Postgres and wait until it is healthy
up:
	docker compose up -d --wait

# stop Postgres (the data stays in its volume)
down:
	docker compose down

# build the API into bin/ and run it
run:
	go build -o bin/api ./cmd/api
	./bin/api

test:
	go test -race ./...
