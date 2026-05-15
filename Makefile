.PHONY: build test lint install clean

build:
	go build -o bin/lega-seriea-pp-cli ./cmd/lega-seriea-pp-cli

test:
	go test ./...

lint:
	golangci-lint run

install:
	go install ./cmd/lega-seriea-pp-cli

clean:
	rm -rf bin/

build-mcp:
	go build -o bin/lega-seriea-pp-mcp ./cmd/lega-seriea-pp-mcp

install-mcp:
	go install ./cmd/lega-seriea-pp-mcp

build-all: build build-mcp
