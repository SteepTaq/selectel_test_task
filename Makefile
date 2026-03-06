.PHONY: build test lint plugin clean install

BINARY_NAME := loglint
PLUGIN_NAME := loglint.so

build:
	go build -o bin/$(BINARY_NAME) ./cmd/loglint

install:
	go install ./cmd/loglint

plugin:
	go build -buildmode=plugin -tags plugin -o bin/$(PLUGIN_NAME) ./plugin

test:
	go test -v -count=1 -race ./...

test-cover:
	go test -v -count=1 -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

lint:
	go vet ./...

clean:
	rm -rf bin/ coverage.out coverage.html
