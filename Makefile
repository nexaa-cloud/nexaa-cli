CURRENT_UID := $(shell id -u):$(shell id -g)

.PHONY: setup lint test fmt generate-graphql validate build

setup:
	go mod vendor

lint:
	docker run --rm -v $(CURDIR):/app -v ~/.cache/golangci-lint/v2.6.2:/root/.cache -w /app golangci/golangci-lint:v2.6.2 golangci-lint run ./...

test:
	go test -race ./...

fmt:
	gofmt -s -w -e .

generate-graphql:
	GO111MODULE=on go run -mod=mod github.com/Khan/genqlient

validate: fmt lint tidy test

build:
	go build -o nexaa .

tidy:
	go mod tidy