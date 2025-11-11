.PHONY: build test lint install clean

BINARY_NAME=ai-cli
VERSION ?= $(shell git describe --tags --abbrev=0 2>/dev/null || echo "v0.0.0")
LDFLAGS = -ldflags "-X main.version=${VERSION}"

build:
	@echo "Building ${BINARY_NAME}..."
	@go build ${LDFLAGS} -o ${BINARY_NAME} .

test:
	@echo "Running tests..."
	@go test -race ./...

lint:
	@echo "Running linter..."
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@$(HOME)/go/bin/golangci-lint run

install: build
	@echo "Installing ${BINARY_NAME}..."
	@mv ${BINARY_NAME} /usr/local/bin/${BINARY_NAME}

clean:
	@echo "Cleaning up..."
	@rm -f ${BINARY_NAME}
	@rm -rf dist/
