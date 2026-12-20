# Local development. The API reads DATABASE_URL and REDIS_URL from the environment.
DATABASE_URL ?= postgres://twitter:twitter@localhost:5433/twitter?sslmode=disable&connect_timeout=5
REDIS_URL ?= redis://localhost:6380/0

export DATABASE_URL REDIS_URL

.PHONY: up down run test seed load explain redis

# start Postgres and Reids wait until it is healthy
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

# fill the database with a graph of 100,000 users (it empties it first)
seed:
	go run ./cmd/seed --users 100000 --seed 1

# run a k6 script from load/, in Docker: make load S=feed
load:
	docker compose run --rm -e VUS -e READERS -e AUTHORS k6 run /load/${S}.js

# what Postgres does to build one user's feed: make explain U=42
Q ?= feed
explain:
	@docker compose exec -T postgres psql -U twitter -v user=$(U) < db/explain/$(Q).sql \
# 	| grep -E "scan|Execution"

# one Redis command, run in the container: make redis C="dbsize"
redis:
	@docker compose exec redis redis-cli $(C)
