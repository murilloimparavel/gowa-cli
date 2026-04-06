.PHONY: build test lint clean test-unit test-e2e test-ax test-all

build:
	go build -o bin/gowa ./cmd/gowa

test: test-unit

test-unit:
	go test -v -race ./...

test-e2e: build
	bash tests/e2e-test.sh

test-ax: build
	go run ./scripts/validate-manifest.go

test-all: test-unit test-ax test-e2e

lint:
	golangci-lint run ./...

clean:
	rm -rf bin/ dist/
