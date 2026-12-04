.DEFAULT_GOAL := help

BIN := bin/rehearse
MODULE := github.com/mediocrates97/upgrade-rehearsal
VERSION ?= dev
COMMIT ?= $(shell git rev-parse --short HEAD)
BUILD_DATE ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS := -X $(MODULE)/internal/buildinfo.Version=$(VERSION) -X $(MODULE)/internal/buildinfo.Commit=$(COMMIT) -X $(MODULE)/internal/buildinfo.Date=$(BUILD_DATE)

.PHONY: help build test tidy clean

help: ## Show available targets
	@awk 'BEGIN {FS = ":.*## "} /^[a-zA-Z_-]+:.*## / {printf "%-16s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Build the CLI into bin/rehearse
	@mkdir -p bin
	go build -ldflags '$(LDFLAGS)' -o $(BIN) ./cmd/rehearse

test: ## Run all unit tests with the race detector
	go test -race ./...

tidy: ## Tidy Go module dependencies
	go mod tidy

clean: ## Remove generated binaries
	rm -rf bin
