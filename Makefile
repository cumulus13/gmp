SHELL := /bin/sh
BIN := gmp
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X main.version=$(VERSION)

.PHONY: build install test vet fmt clean

build:
	go build -ldflags "$(LDFLAGS)" -o $(BIN) ./cmd/gmp

install:
	go install -ldflags "$(LDFLAGS)" ./cmd/gmp

test:
	go test ./... -v

vet:
	go vet ./...

fmt:
	gofmt -w .

clean:
	rm -rf $(BIN) $(BIN).exe dist
