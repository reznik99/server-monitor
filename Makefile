BINARY_NAME := server-monitor
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
# Reproducible build: pinned toolchain, no environment, cgo, build paths or git state.
GOBUILD := GOTOOLCHAIN=go$(shell go list -m -f '{{.GoVersion}}') GOENV=off GOFLAGS= GOEXPERIMENT= CGO_ENABLED=0 \
	go build -trimpath -buildvcs=false -ldflags "-X main.Version=$(VERSION)"
DIST_DIR := dist

.PHONY: all lint test build build-amd64 build-arm64 clean

all: lint test build

lint:
	@echo "==> Linting..."
	golangci-lint run ./...
	staticcheck -checks 'all' ./...

test:
	@echo "==> Running tests..."
	# TODO: add tests
	go test ./...

build: build-amd64 build-arm64

build-amd64:
	@echo "==> Building $(BINARY_NAME) (linux/amd64)..."
	GOOS=linux GOARCH=amd64 $(GOBUILD) -o $(DIST_DIR)/$(BINARY_NAME)-linux-amd64

build-arm64:
	@echo "==> Building $(BINARY_NAME) (linux/arm64)..."
	GOOS=linux GOARCH=arm64 $(GOBUILD) -o $(DIST_DIR)/$(BINARY_NAME)-linux-arm64

clean:
	@echo "==> Cleaning..."
	rm -rf $(DIST_DIR)/$(BINARY_NAME)-*
