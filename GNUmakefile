# dzero — build and test (GNU Make). On FreeBSD use gmake.

BINARY   := dzero
VERSION  ?= $(shell v=$$(cat VERSION 2>/dev/null | tr -d '\n\r'); [ -n "$$v" ] && echo "v$$v" || echo "v0.1.0")
COMMIT   := $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
BRANCH   := $(shell git symbolic-ref -q --short HEAD 2>/dev/null || echo "unknown")
BUILDDATE := $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS  := -ldflags '-s -w -X github.com/hrodrig/dzero/internal/cli.Version=$(VERSION) -X github.com/hrodrig/dzero/internal/cli.Commit=$(COMMIT) -X github.com/hrodrig/dzero/internal/cli.BuildDate=$(BUILDDATE) -X github.com/hrodrig/dzero/internal/cli.Branch=$(BRANCH)'

.DEFAULT_GOAL := help

.PHONY: help build install clean test lint lint-fix

help:
	@echo "dzero — declarative stack pipeline CLI"
	@echo "  build     Build ./bin/dzero"
	@echo "  install   go install"
	@echo "  test      go test ./..."
	@echo "  lint      gofmt -s, go vet"
	@echo "  clean     Remove ./bin/dzero"

build:
	@mkdir -p bin
	go build -trimpath $(LDFLAGS) -o bin/$(BINARY) ./cmd/dzero

install:
	go install -trimpath $(LDFLAGS) ./cmd/dzero

clean:
	rm -f bin/$(BINARY)

test:
	go test ./...

lint:
	@test -z "$$(gofmt -s -l .)" || (echo "gofmt -s -l:"; gofmt -s -l .; exit 1)
	go vet ./...

lint-fix:
	gofmt -s -w .
