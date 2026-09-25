.PHONY: build test test-integration test-all coverage lint

build:
	go build -o bin/calculator ./cmd/calculator

test:
	go test -race ./...

test-integration:
	go test -race -tags integration -count=1 ./integration/...

test-all: test test-integration

coverage:
	go test -coverprofile=coverage.out ./internal/...
	go tool cover -func=coverage.out

lint:
	gofmt -l . | (! grep .)
	go vet ./...
	go vet -tags integration ./...
