APP     := amphetamine
CMD     := ./cmd/amphetamine
BIN_DIR := bin
BINARY  := $(BIN_DIR)/$(APP)
VERSION := $(shell cat VERSION 2>/dev/null || echo dev)
LDFLAGS := -s -w -X main.version=$(VERSION)

.PHONY: all build universal install vet fmt fmt-check clean

all: build

## build: compile for the current macOS architecture
build:
	@mkdir -p $(BIN_DIR)
	CGO_ENABLED=1 go build -trimpath -ldflags="$(LDFLAGS)" -o $(BINARY) $(CMD)

## universal: build a universal (arm64 + amd64) binary plus both per-arch binaries
universal:
	@mkdir -p $(BIN_DIR)
	CGO_ENABLED=1 GOOS=darwin GOARCH=arm64 go build -trimpath -ldflags="$(LDFLAGS)" -o $(BIN_DIR)/$(APP)-darwin-arm64 $(CMD)
	CGO_ENABLED=1 GOOS=darwin GOARCH=amd64 go build -trimpath -ldflags="$(LDFLAGS)" -o $(BIN_DIR)/$(APP)-darwin-amd64 $(CMD)
	lipo -create -output $(BINARY) $(BIN_DIR)/$(APP)-darwin-arm64 $(BIN_DIR)/$(APP)-darwin-amd64

## install: install the binary into /usr/local/bin (may require sudo)
install: build
	install -d /usr/local/bin
	install -m 0755 $(BINARY) /usr/local/bin/$(APP)

vet:
	go vet ./...

fmt:
	gofmt -w ./cmd

fmt-check:
	@test -z "$$(gofmt -l ./cmd)" || { echo "gofmt required on:"; gofmt -l ./cmd; exit 1; }

clean:
	rm -rf $(BIN_DIR)
