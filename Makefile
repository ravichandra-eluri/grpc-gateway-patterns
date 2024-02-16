IMG ?= ghcr.io/ravichandra-eluri/grpc-gateway-patterns:latest

.PHONY: all build test lint generate docker-build docker-push run-server run-gateway

all: build

build:
	go build -o bin/server ./cmd/server
	go build -o bin/gateway ./cmd/gateway

test:
	go test ./... -v -coverprofile cover.out

lint:
	golangci-lint run ./...

## Generate Go code from proto (requires buf)
generate:
	buf generate

docker-build:
	docker build -t $(IMG) .

docker-push:
	docker push $(IMG)

run-server:
	go run ./cmd/server --addr=:9090 --jwt-secret=dev-secret

run-gateway:
	go run ./cmd/gateway --http-addr=:8080 --grpc-addr=localhost:9090
