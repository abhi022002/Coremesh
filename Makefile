
.PHONY: lint gen

lint:
	buf format -d --exit-code
	buf lint

gen:
	buf generate
	go mod tidy
