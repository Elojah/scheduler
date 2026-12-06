GO                 = go
GOFMT              = gofmt
# Pure Go, SQLite included: the binary cross-compiles, such as GOOS=linux GOARCH=arm64 make build.
CGO_ENABLED       ?= 0
BIN                = bin/scheduler
BIN_WEB            = bin/web_client
VERSION           ?= $(shell git describe --tags --always 2>/dev/null || echo dev)
CONFIG            ?= config/scheduler/local.json
CONFIG_WEB        ?= config/web_client/local.json

# For CI
ifneq ($(wildcard ./bin/golangci-lint),)
	GOLINT = $(CURDIR)/bin/golangci-lint
else
	GOLINT = golangci-lint
endif

V                 = 0
Q                 = $(if $(filter 1,$V),,@)
M                 = $(shell printf "\033[0;35m▶\033[0m")

.PHONY: all
all: check

# Tidy
.PHONY: tidy
tidy: ## Run go mod tidy
	$(info $(M) running go mod tidy) @
	$Q $(GO) mod tidy

# Check
.PHONY: check
check: lint test ## Run lint and tests

# Lint
.PHONY: lint
lint: ## Run golangci-lint
	$(info $(M) running $(GOLINT))
	$Q $(GOLINT) run

# Test
.PHONY: test
# -cpu 1,4 varies interleavings, -shuffle catches tests that depend on each other.
test: ## Run tests with race detector, shuffled, with GOMAXPROCS 1 and 4
	$(info $(M) running go test) @
	$Q $(GO) test -cover -race -shuffle=on -cpu 1,4 -v ./...

# Build
.PHONY: build
build: ## Build bin/scheduler, without cgo
	$(info $(M) building $(BIN)) @
	$Q CGO_ENABLED=$(CGO_ENABLED) $(GO) build -trimpath -ldflags '-X main.version=$(VERSION)' -o $(BIN) ./cmd/scheduler

.PHONY: web_client
web_client: ## Build bin/web_client, without cgo
	$(info $(M) building $(BIN_WEB)) @
	$Q CGO_ENABLED=$(CGO_ENABLED) $(GO) build -trimpath -ldflags '-X main.version=$(VERSION)' -o $(BIN_WEB) ./cmd/web_client

.PHONY: client
client: ## Build the web UI into cmd/client/dist
	$(info $(M) building client) @
	$Q cd cmd/client && npm ci --no-audit --no-fund && npm run build

# Run
.PHONY: run
# A broker: docker compose up -d mosquitto
run: ## Run the scheduler with CONFIG (config/scheduler/local.json), on the broker at localhost:1883
	$Q $(GO) run ./cmd/scheduler $(CONFIG)

.PHONY: run-web_client
# The client: make client, or npm run dev in cmd/client, which proxies /api to it
run-web_client: ## Run the web UI with CONFIG_WEB (config/web_client/local.json) on localhost:8080
	$Q $(GO) run ./cmd/web_client $(CONFIG_WEB)

.PHONY: run-simulator
# go.mod's sunspec, as docker-compose.yml's tag should be.
run-simulator: ## Run sunspec's simulated inverter on localhost:1502, a day every 10 minutes
	$Q $(GO) run github.com/elojah/sunspec/v2/cmd/simulator -address localhost:1502 -day 10m

# Generate (mocks)
.PHONY: generate
generate: ## Generate mocks using moq
	$(info $(M) running go generate for mocks) @
	$Q find ./internal -name '*_moq.go' -delete
	$Q $(GO) generate ./internal/...

## Helpers

.PHONY: fmt
fmt: ## Format code
	$(info $(M) running $(GOFMT)) @
	$Q $(GOFMT) -l -w .

.PHONY: doc
doc: ## Print package documentation
	$(info $(M) running go doc) @
	$Q $(GO) doc -all ./internal/schedule

.PHONY: help
help: ## Print this
	@grep -E '^[ a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-15s\033[0m %s\n", $$1, $$2}'
