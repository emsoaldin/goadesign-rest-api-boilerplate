MODULE := github.com/emsoaldin/goadesign-rest-api-boilerplate
GOA    := $(shell go env GOPATH)/bin/goa

.PHONY: deps gen tidy build run docker-up docker-down migrate test openapi

deps:
	go install goa.design/goa/v3/cmd/goa@v3.20.0
	go mod download

gen:
	$(GOA) gen $(MODULE)/design

tidy:
	go mod tidy

build:
	go build -o bin/server ./cmd/server

run:
	go run ./cmd/server

docker-up:
	docker compose up -d

docker-down:
	docker compose down

test:
	go test ./...

openapi:
	@echo "OpenAPI specs:"
	@ls -1 gen/http/openapi*.json gen/http/openapi*.yaml
