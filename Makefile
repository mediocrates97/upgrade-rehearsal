.DEFAULT_GOAL := help

BIN := bin/rehearse
MODULE := github.com/mediocrates97/upgrade-rehearsal
VERSION ?= dev
COMMIT ?= $(shell git rev-parse --short HEAD)
BUILD_DATE ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS := -X $(MODULE)/internal/buildinfo.Version=$(VERSION) -X $(MODULE)/internal/buildinfo.Commit=$(COMMIT) -X $(MODULE)/internal/buildinfo.Date=$(BUILD_DATE)
LINT_VERSION := $(shell cat .golangci-version)

.PHONY: help build test test-integration test-helm-integration demo-images e2e tidy clean fmt format-check lint verify

help: ## Show available targets
	@awk 'BEGIN {FS = ":.*## "} /^[a-zA-Z_-]+:.*## / {printf "%-16s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

build: ## Build the CLI into bin/rehearse
	@mkdir -p bin
	go build -ldflags '$(LDFLAGS)' -o $(BIN) ./cmd/rehearse

test: ## Run all unit tests with the race detector
	go test -race ./...

test-integration: ## Run Docker Compose integration tests
	go test -race -tags integration ./internal/target/compose/... ./internal/step/... ./internal/cli/...

test-helm-integration: ## Rehearse demo paths on a disposable kind cluster
	go test -tags helm_integration -timeout=35m ./test/helm

demo-images: ## Build the four local demo application images
	@for version in 1.0.0 1.1.0 1.2.0 2.0.0; do \
		docker build --build-arg APP_VERSION=$$version -t demo-app:$$version examples/demo-app || exit 1; \
	done

e2e: ## Build and rehearse all demo path matrices with Docker
	go test -tags=e2e -timeout=15m ./test/e2e

tidy: ## Tidy Go module dependencies
	go mod tidy

clean: ## Remove generated binaries
	rm -rf bin

fmt: ## Format Go source files
	golangci-lint fmt

format-check: ## Check Go formatting without changing files
	@diff="$$(golangci-lint fmt --diff)" || exit; if [ -n "$$diff" ]; then printf '%s\n' "$$diff"; exit 1; fi

lint: ## Run the pinned golangci-lint version
	@installed="$$(golangci-lint version | awk '{print $$4}')"; test "$$installed" = "$(LINT_VERSION)" || { echo "golangci-lint $(LINT_VERSION) required, found $$installed" >&2; exit 1; }
	golangci-lint run ./...

verify: ## Run all checks that do not require Docker
	@$(MAKE) format-check lint test
	@python3 -m unittest discover -s scripts -p 'test_*.py'
	@./hack/verify-tidy.sh
	@./hack/verify-headers.sh
	@./hack/verify-commits.sh
	@./hack/verify-actions-pinned.sh
	@./hack/verify-doc-versions.sh
