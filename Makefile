GO ?= go
STEPS := $(patsubst %/,%,$(sort $(wildcard [0-9][0-9]-*)))
RUN_TARGETS := $(addprefix run-,$(STEPS))

.DEFAULT_GOAL := help

.PHONY: help build vet test fmt fmtcheck check run clean $(RUN_TARGETS)

help: ## Show available targets
	@grep -E '^[a-zA-Z0-9_%-]+:.*?## ' $(MAKEFILE_LIST) \
		| awk 'BEGIN {FS = ":.*?## "} {printf "  %-24s %s\n", $$1, $$2}'
	@echo "  run-<step>              Run one step (e.g. make run-01-add-import)"
	@echo "  steps:                  $(STEPS)"

build: ## Build all steps
	$(GO) build ./...

vet: ## Run go vet on all steps
	$(GO) vet ./...

test: ## Run go test (includes checking step output against READMEs)
	$(GO) test ./...

fmt: ## Format all Go files with gofmt
	gofmt -w .

fmtcheck: ## Fail if any Go file is not gofmt-formatted
	@files=$$(gofmt -l .); \
	if [ -n "$$files" ]; then echo "unformatted files:"; echo "$$files"; exit 1; fi

check: fmtcheck vet build test ## Run all checks

run: ## Run every step in order
	@for d in $(STEPS); do echo "===== $$d ====="; $(GO) run ./$$d || exit 1; done

$(RUN_TARGETS): run-%: ## Run one step (e.g. make run-01-add-import)
	$(GO) run ./$*

clean: ## Remove Go build/test artifacts
	$(GO) clean ./...
