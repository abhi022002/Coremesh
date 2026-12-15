.PHONY: lint gen run test test_race

lint:
	buf format -d --exit-code
	buf lint

gen:
	buf generate
	go mod tidy

run:
	go run ./cmd/coremesh

test:
	go test ./... -v

test_race:
	go test -race ./... -v


.PHONY: db-up db-down

db-up:
	docker compose up -d

db-down:
	docker compose down
