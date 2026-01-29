include .env

COVER_PROFILE := coverage.out
COVER_HTML := coverage.html
UNIT_PACKAGES := $(shell go list ./... | grep -v cmd/service-courier |grep -v mocks | grep -v internal/storage | grep -v internal/apperr | grep -v internal/domain)
INTEGRATION_PACKAGES := \
    ./internal/storage/db \
    ./internal/storage/courier \
    ./internal/storage/delivery
DBURL := "host=$(POSTGRES_HOST) user=$(POSTGRES_USER) password=$(POSTGRES_PASSWORD) dbname=$(POSTGRES_DB) sslmode=disable"
LINT_BIN := $(CURDIR)/bin/golangci-lint
LINT_VER := latest

.PHONY: generate
generate:
	@echo "Generating mocks"
	@find . -name "mock_*.go" -delete
	@go generate ./...

.PHONY: run
run: docker-up
	@echo "Waiting for database to be ready"
	@sleep 2
	@echo "Starting service-courier on port $(PORT)"
	@go run ./cmd/service-courier --port $(PORT)

.PHONY: tidy
tidy:
	@echo "go mod tidy"
	@go mod tidy

.PHONY: test
test:
	@echo "==> running unit tests"
	@go test -count=1 $(UNIT_PACKAGES)

test-integration:
	@echo "==> running integration tests"
	@go test -count=1 -tags=integration -p 1 $(INTEGRATION_PACKAGES)

.PHONY: test-all
test-all: test test-integration

.PHONY: coverage
coverage:
	@echo "==> running unit tests + integration tests with coverage"
	@go test -covermode=atomic -coverprofile=coverage.out ./internal/httpapi ./internal/httpapi/couriers ./internal/httpapi/deliveries ./internal/service ./pkg/config
	@go test -tags=integration -p 1 -covermode=atomic -coverprofile=coverage_it.out ./internal/storage/db ./internal/storage/courier ./internal/storage/delivery
	@echo "==> merging coverage profiles"
	@echo "mode: atomic" > coverage_all.out
	@grep -h -v "mode:" coverage.out coverage_it.out >> coverage_all.out
	@rm coverage.out coverage_it.out
	@go tool cover -func=coverage_all.out | grep total:

.PHONY: coverage-html
coverage-html: coverage
	@go tool cover -html=coverage_all.out -o coverage.html
	@echo "coverage.html generated"

.PHONY: migrate-up
migrate-up:
	@echo "goose up"
	@goose -dir ./migrations postgres $(DBURL) up

.PHONY: migrate-down
migrate-down:
	@echo "goose down"
	@goose -dir ./migrations postgres $(DBURL) down

.PHONY: migrate-status
migrate-status:
	@echo "goose status"
	@goose -dir ./migrations postgres $(DBURL) status

.PHONY: migrate-create
migrate-create:
	@if [ -z "$(name)" ]; then echo "usage: make migrate-create name=add_table"; exit 1; fi
	@echo "goose create $(name)"
	@goose -dir ./migrations create $(name) sql

.PHONY: docker-up
docker-up:
	@echo "docker compose up -d"
	@docker compose up -d

.PHONY: docker-down
docker-down:
	@echo "docker compose down"
	@docker compose down


.PHONY: clean
clean:
	@echo "cleaning test and coverage artifacts"
	@rm -f coverage.out coverage.html
	@rm -f coverage_unit.out coverage_integration.out
	@rm -f *.test
	@find . -type f -name '*.test' -delete 2>/dev/null || true
	@echo "clean complete."

.PHONY: install-lint
install-lint:
	@if [ ! -f $(LINT_BIN) ]; then \
		echo "installing golangci-lint $(LINT_VER)"; \
		curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/master/install.sh | sh -s -- -b $(CURDIR)/bin $(LINT_VER); \
	fi

.PHONY: lint
lint: install-lint
	@echo "running golangci-lint"
	@$(LINT_BIN) run ./...

.PHONY: lint-fix
lint-fix: install-lint
	@echo "running golangci-lint fix"
	@$(LINT_BIN) run --fix ./...