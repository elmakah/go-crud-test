APP_NAME=go-crud-test

.PHONY: run test build tidy

run:
	go run main.go

test:
	go test ./...

build:
	go build -o bin/$(APP_NAME)

tidy:
	go mod tidy
