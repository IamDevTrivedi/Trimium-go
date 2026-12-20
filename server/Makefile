.SHELLFLAGS   := -eu -o pipefail -c
.DEFAULT_GOAL := help

DEV_ENV  ?= development
PROD_ENV ?= production

GEOIP_DB_PATH := data/geoip/GeoLite2-City.mmdb

GOLANGCI_LINT_VERSION ?= v2.14.0
GOVULNCHECK_VERSION   ?= v1.9.0
AIR_VERSION           ?= v1.67.4

COMPOSE_FILE      := docker-compose.dev.yml
TEST_COMPOSE_FILE := docker-compose.test.yml

FUZZ_TIME   ?= 1m
BENCH_TIME  ?= 1s
BENCH_COUNT ?= 5

FUZZ_TARGETS := \
	./internal/crypto:FuzzDecryptSecret \
	./internal/crypto:FuzzAESRoundTrip \
	./internal/crypto:FuzzVerifyAccessToken \
	./internal/crypto:FuzzVerifyTOTP \
	./internal/crypto:FuzzVerifyPassword \
	./internal/validation:FuzzValidators \
	./internal/pagination:FuzzPagination \
	./internal/request:FuzzBindJSON \
	./internal/emailtemplates:FuzzEmailTemplatesEscape \
	./internal/middleware:FuzzUserAgentAndIP \
	./internal/tasks:FuzzParseEmailPayload

.PHONY: help tools-install build \
	    run-api run-email-worker \
	    fmt fmt-check lint lint-check lint-version-check vet-check vuln-check tidy tidy-check \
	    test-unit test-coverage test-integration test-e2e test-fuzz test-bench \
	    dev-stack-up dev-stack-down dev-stack-rm test-stack-up test-stack-down \
	    geoip-update geoip-check

help:
	@echo "Usage: make <target>"
	@echo ""
	@echo "Setup & Build:"
	@echo "  help              Show available targets"
	@echo "  tools-install     Install pinned dev tooling (golangci-lint, air)"
	@echo "  build             Compile all packages"
	@echo ""
	@echo "Run:"
	@echo "  run-api           Run the API with live reload (air)"
	@echo "  run-email-worker  Run the email worker in development mode"
	@echo ""
	@echo "Quality & Security:"
	@echo "  fmt               Format Go source files"
	@echo "  fmt-check         Fail if any Go files are not formatted"
	@echo "  lint              Run golangci-lint with automatic fixes"
	@echo "  lint-check        Run golangci-lint without fixes"
	@echo "  vet-check         Run go vet on all packages"
	@echo "  vuln-check        Scan for known vulnerabilities (govulncheck)"
	@echo "  tidy              Tidy go.mod and go.sum"
	@echo "  tidy-check        Verify module files and fail if go.mod or go.sum need tidying"
	@echo ""
	@echo "Tests:"
	@echo "  test-unit         Run unit tests"
	@echo "  test-coverage     Run coverage tests and print total coverage"
	@echo "  test-integration  Run integration tests against docker-compose.test.yml"
	@echo "  test-e2e          Run end-to-end journeys against real binaries and test stack"
	@echo "  test-fuzz         Run all fuzz targets (override FUZZ_TIME=1m)"
	@echo "  test-bench        Run benchmarks (override BENCH_TIME=1s BENCH_COUNT=5)"
	@echo ""
	@echo "Docker Stacks:"
	@echo "  dev-stack-up      Start the docker compose development stack"
	@echo "  dev-stack-down    Stop the docker compose development stack"
	@echo "  dev-stack-rm      Stop and remove dev containers and volumes"
	@echo "  test-stack-up     Start the isolated test docker compose stack"
	@echo "  test-stack-down   Stop and remove test containers and volumes"
	@echo ""
	@echo "GeoIP:"
	@echo "  geoip-update      Download GeoLite2 database (needs MAXMIND_LICENSE_KEY)"
	@echo "  geoip-check       Fail if the GeoIP database is missing"
	@echo ""

# Setup & Build
tools-install:
	go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)
	go install github.com/air-verse/air@$(AIR_VERSION)

build:
	go build ./...

# Run
run-api:
	air

run-email-worker:
	APP_ENV=$(DEV_ENV) go run ./cmd/emailworker

# Quality & Security
fmt:
	gofmt -w .

fmt-check:
	@unformatted="$$(gofmt -l .)"; \
	if [ -n "$$unformatted" ]; then \
		echo "Unformatted files:"; \
		echo "$$unformatted"; \
		exit 1; \
	fi

lint-version-check:
	@command -v golangci-lint >/dev/null 2>&1 || { echo "golangci-lint is not installed. Run: make tools-install"; exit 1; }
	@expected="$(GOLANGCI_LINT_VERSION)"; \
	expected="$${expected#v}"; \
	actual="$$(golangci-lint version --short)"; \
	actual="$${actual#v}"; \
	if [ "$$actual" != "$$expected" ]; then \
		echo "golangci-lint version mismatch: have v$$actual, want v$$expected. Run: make tools-install"; \
		exit 1; \
	fi

lint: lint-version-check
	golangci-lint run --fix

lint-check: lint-version-check
	golangci-lint run
	golangci-lint fmt --diff

vet-check:
	go vet ./...

vuln-check:
	go run golang.org/x/vuln/cmd/govulncheck@$(GOVULNCHECK_VERSION) ./...

tidy:
	go mod tidy

tidy-check:
	go mod download
	go mod verify
	go mod tidy -diff

# Tests
test-unit:
	go test ./... -race -count=1

test-coverage:
	@tmp="$$(mktemp -d)"; \
	trap 'rm -rf "$$tmp"' EXIT; \
	go test ./... -coverprofile="$$tmp/coverage.out" -covermode=count -count=1; \
	go tool cover -func="$$tmp/coverage.out" | tail -1; \
	go tool cover -html="$$tmp/coverage.out" -o "$$tmp/coverage.html"

test-integration:
	@trap 'docker compose -f $(TEST_COMPOSE_FILE) down -v --remove-orphans' EXIT; \
	docker compose -f $(TEST_COMPOSE_FILE) up -d --wait; \
	go test -tags=integration -race -count=1 -p 1 ./...

test-e2e:
	@tmp="$$(mktemp -d)"; \
	trap 'rm -rf "$$tmp"; docker compose -f $(TEST_COMPOSE_FILE) down -v --remove-orphans' EXIT; \
	docker compose -f $(TEST_COMPOSE_FILE) up -d --wait; \
	go build -o "$$tmp/api" ./cmd/api; \
	go build -o "$$tmp/emailworker" ./cmd/emailworker; \
	E2E_API_BIN="$$tmp/api" E2E_EMAILWORKER_BIN="$$tmp/emailworker" go test -tags=e2e -race -count=1 -v ./e2e/...

test-fuzz:
	@for entry in $(FUZZ_TARGETS); do \
		pkg="$${entry%%:*}"; \
		fn="$${entry##*:}"; \
		echo "==> $$pkg ($$fn, fuzztime=$(FUZZ_TIME))"; \
		go test "$$pkg" -run='^$$' -fuzz="^$${fn}$$" -fuzztime="$(FUZZ_TIME)"; \
	done

test-bench:
	go test -run='^$$' -bench=. -benchmem -count="$(BENCH_COUNT)" -benchtime="$(BENCH_TIME)" ./...

# Docker Stacks
dev-stack-up:
	docker compose -f $(COMPOSE_FILE) up -d

dev-stack-down:
	docker compose -f $(COMPOSE_FILE) down

dev-stack-rm:
	docker compose -f $(COMPOSE_FILE) down -v --remove-orphans

test-stack-up:
	docker compose -f $(TEST_COMPOSE_FILE) up -d --wait

test-stack-down:
	docker compose -f $(TEST_COMPOSE_FILE) down -v --remove-orphans

# GeoIP
geoip-update:
	@test -n "$${MAXMIND_LICENSE_KEY:-}" || { echo "MAXMIND_LICENSE_KEY is not set"; exit 1; }
	go run ./cmd/geoipupdate

geoip-check:
	@test -f $(GEOIP_DB_PATH) || { echo "Missing $(GEOIP_DB_PATH). Run: make geoip-update"; exit 1; }
