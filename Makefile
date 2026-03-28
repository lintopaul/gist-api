APP_NAME := gist-api
BIN_DIR := bin
BIN := $(BIN_DIR)/server
PORT ?= 8080

.PHONY: build run test fmt clean docker-build docker-run

build:
	@mkdir -p $(BIN_DIR)
	go build -o $(BIN) ./cmd/server

run:
	go run ./cmd/server

test:
	go test ./... -v

fmt:
	go fmt ./...

clean:
	rm -rf $(BIN_DIR)

docker-build:
	docker build -t $(APP_NAME) .

docker-run:
	docker run --rm -p $(PORT):8080 $(APP_NAME)