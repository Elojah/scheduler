GO                 = go
# Pure Go, SQLite included: the binary cross-compiles, such as GOOS=linux GOARCH=arm64 make build.
CGO_ENABLED       ?= 0

# For CI
ifneq ($(wildcard ./bin/golangci-lint),)
	GOLINT = $(CURDIR)/bin/golangci-lint
else
	GOLINT = golangci-lint
endif

.PHONY: check
check: lint test ## Run lint and tests

.PHONY: lint
lint: ## Run golangci-lint
	$(GOLINT) run

.PHONY: test
# -cpu 1,4 varies interleavings, -shuffle catches tests that depend on each other.
test: ## Run tests with race detector, shuffled, with GOMAXPROCS 1 and 4
	$(GO) test -cover -race -shuffle=on -cpu 1,4 ./cmd/scheduler

.PHONY: build
build: ## Build bin/scheduler, without cgo
	CGO_ENABLED=$(CGO_ENABLED) $(GO) build -trimpath -o bin/scheduler ./cmd/scheduler

.PHONY: client
client: ## Build the dashboard into cmd/client/dist
	cd cmd/client && npm ci --no-audit --no-fund && npm run build

.PHONY: run
run: ## Run on localhost:8080, with .env's ENTSOE_TOKEN if there is one
	set -a; [ ! -f .env ] || . ./.env; $(GO) run ./cmd/scheduler

.PHONY: help
help: ## Print this
	@grep -E '^[ a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "%-10s %s\n", $$1, $$2}'
