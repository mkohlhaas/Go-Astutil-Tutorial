GO ?= go
STEPS := $(patsubst %/,%,$(sort $(wildcard [0-9][0-9]-*)))

.DEFAULT_GOAL := help

.PHONY: help build vet test fmt fmtcheck check run step clean

help: ## Show available targets
	@grep -E '^[a-zA-Z0-9_-]+:.*?## ' $(MAKEFILE_LIST) \
		| awk 'BEGIN {FS = ":.*?## "} {printf "  %-14s %s\n", $$1, $$2}'

build: ## Build all steps
	$(GO) build ./...

vet: ## Run go vet on all steps
	$(GO) vet ./...

test: ## Run go test on all steps
	$(GO) test ./...

fmt: ## Format all Go files with gofmt
	gofmt -w .

fmtcheck: ## Fail if any Go file is not gofmt-formatted
	@files=$$(gofmt -l .); \
	if [ -n "$$files" ]; then echo "unformatted files:"; echo "$$files"; exit 1; fi

check: fmtcheck vet build test ## Run all checks

run: ## Run every step in order
	@for d in $(STEPS); do echo "===== $$d ====="; $(GO) run ./$$d || exit 1; done

step: ## Run one step: make step STEP=03-delete-import
	@if [ -z "$(STEP)" ] || [ ! -d "$(STEP)" ]; then \
		echo "usage: make step STEP=<directory> (e.g. 03-delete-import)"; exit 1; \
	fi
	$(GO) run ./$(STEP)

clean: ## Remove Go build/test artifacts
	$(GO) clean ./...
