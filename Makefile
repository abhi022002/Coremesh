
.PHONY: lint gen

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
.PHONY: lint gen
