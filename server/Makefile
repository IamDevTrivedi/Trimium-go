.SHELLFLAGS   := -eu -o pipefail -c
.DEFAULT_GOAL := help

DEV_ENV  ?= development
PROD_ENV ?= production

GEOIP_DB_PATH := data/geoip/GeoLite2-City.mmdb

GOLANGCI_LINT_VERSION ?= v2.14.0
GOVULNCHECK_VERSION   ?= v1.9.0
AIR_VERSION           ?= v1.67.4

COMPOSE_FILE := docker-compose.dev.yml

.PHONY: help tools build dev run-email-worker vet test-unit test-coverage fmt \
	    fmt-check lint lint-check golangci-lint-version-check govulncheck tidy \
	    tidy-check ci check up down rm geoip-update geoip-check

help:
	@echo "Usage: make <target>"
	@echo ""
	@echo "Targets:"
	@echo "  help          Show available targets"
	@echo "  tools         Install pinned dev tooling (golangci-lint, air)"
	@echo "  build         Compile all packages"
	@echo "  dev           Run the API with live reload (air)"
	@echo "  run-email-worker  Run the email worker in development mode"
	@echo "  vet           Run go vet on all packages"
	@echo "  test-unit     Run unit tests"
	@echo "  test-coverage Run coverage tests and print total coverage"
	@echo "  fmt           Format Go source files"
	@echo "  fmt-check     Fail if any Go files are not formatted"
	@echo "  lint          Run golangci-lint with automatic fixes"
	@echo "  lint-check    Run golangci-lint without fixes"
	@echo "  govulncheck   Scan for known vulnerabilities"
	@echo "  tidy          Tidy go.mod and go.sum"
	@echo "  tidy-check    Verify module files and fail if go.mod or go.sum need tidying"
	@echo "  ci            Run all CI checks (stops at first failure)"
	@echo "  check         Alias for ci"
	@echo "  up            Start the docker compose development stack"
	@echo "  down          Stop the docker compose development stack"
	@echo "  rm            Stop and remove all containers and volumes"
	@echo "  geoip-update  Download GeoLite2 database (needs MAXMIND_LICENSE_KEY)"
	@echo "  geoip-check   Fail if the GeoIP database is missing"
	@echo ""

tools:
	go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)
	go install github.com/air-verse/air@$(AIR_VERSION)

build:
	go build ./...

run-api:
	air

run-email-worker:
	APP_ENV=$(DEV_ENV) go run ./cmd/emailworker

vet:
	go vet ./...

test-unit:
	go test ./... -race -count=1

test-coverage:
	@tmp="$$(mktemp -d)"; \
	trap 'rm -rf "$$tmp"' EXIT; \
	go test ./... -coverprofile="$$tmp/coverage.out" -covermode=count -count=1; \
	go tool cover -func="$$tmp/coverage.out" | tail -1; \
	go tool cover -html="$$tmp/coverage.out" -o "$$tmp/coverage.html"

fmt:
	gofmt -w .

fmt-check:
	@unformatted="$$(gofmt -l .)"; \
	if [ -n "$$unformatted" ]; then \
		echo "Unformatted files:"; \
		echo "$$unformatted"; \
		exit 1; \
	fi

golangci-lint-version-check:
	@command -v golangci-lint >/dev/null 2>&1 || { echo "golangci-lint is not installed. Run: make tools"; exit 1; }
	@expected="$(GOLANGCI_LINT_VERSION)"; \
	expected="$${expected#v}"; \
	actual="$$(golangci-lint version --short)"; \
	actual="$${actual#v}"; \
	if [ "$$actual" != "$$expected" ]; then \
		echo "golangci-lint version mismatch: have v$$actual, want v$$expected. Run: make tools"; \
		exit 1; \
	fi

lint: golangci-lint-version-check
	golangci-lint run --fix

lint-check: golangci-lint-version-check
	golangci-lint run
	golangci-lint fmt --diff

govulncheck:
	go run golang.org/x/vuln/cmd/govulncheck@$(GOVULNCHECK_VERSION) ./...

tidy:
	go mod tidy

tidy-check:
	go mod download
	go mod verify
	go mod tidy -diff

ci: tidy-check fmt-check lint-check vet test-unit test-coverage build govulncheck
	@echo "All CI checks passed successfully!"

check: ci

up:
	docker compose -f $(COMPOSE_FILE) up -d

down:
	docker compose -f $(COMPOSE_FILE) down

rm:
	docker compose -f $(COMPOSE_FILE) down -v --remove-orphans

geoip-update:
	@test -n "$${MAXMIND_LICENSE_KEY:-}" || { echo "MAXMIND_LICENSE_KEY is not set"; exit 1; }
	go run ./cmd/geoipupdate

geoip-check:
	@test -f $(GEOIP_DB_PATH) || { echo "Missing $(GEOIP_DB_PATH). Run: make geoip-update"; exit 1; }