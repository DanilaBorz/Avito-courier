include .env

DBURL="host=$(POSTGRES_HOST) user=$(POSTGRES_USER) password=$(POSTGRES_PASSWORD) dbname=$(POSTGRES_DB) sslmode=disable"

migrate-up:
	@goose -dir ./migrations postgres $(DBURL) up

migrate-down:
	@goose -dir ./migrations postgres $(DBURL) down

migrate-status:
	@goose -dir ./migrations postgres $(DBURL) status

migrate-create:
	@if [ -z "$(name)" ]; then echo "Usage: make migrate-create name=add_table"; exit 1; fi
	@goose -dir ./migrations create $(name) sql

UNIT_PKGS := $(shell go list ./... \
	| grep -v internal/storage \
	| grep -v cmd/service-courier \
	| grep -v internal/domain \
	| grep -v internal/apperr)

INTEGRATION_PKGS := ./internal/storage/db ./internal/storage/courier ./internal/storage/delivery

COVER_PROFILE := coverage.out
COVER_HTML := coverage.html

.PHONY: test test-unit test-integration test-all coverage coverage-html

test: test-unit

test-unit:
	@echo "==> Running unit tests"
	@go test $(UNIT_PKGS) -cover -count=1

test-integration:
	@echo "==> Running integration tests (tag=integration, sequential)"
	@go test -tags=integration ./internal/storage/db -count=1 -v
	@go test -tags=integration ./internal/storage/courier -count=1 -v
	@go test -tags=integration ./internal/storage/delivery -count=1 -v

test-all: test-unit test-integration

coverage:
	@echo "==> Running unit tests with coverage (no integration)"
	@go test $(UNIT_PKGS) -coverprofile=coverage_unit.out -count=1

	@echo "==> Running integration tests with coverage (tag=integration)"
	@go test -tags=integration $(INTEGRATION_PKGS) -coverprofile=coverage_integration.out -p 1 -count=1

	@echo "==> Merging unit and integration coverage into $(COVER_PROFILE)"
	@echo "mode: set" > $(COVER_PROFILE)
	@tail -n +2 coverage_unit.out >> $(COVER_PROFILE) || true
	@tail -n +2 coverage_integration.out >> $(COVER_PROFILE) || true
	@rm -f coverage_unit.out coverage_integration.out

	@echo
	@echo "==> Coverage summary (unit + integration):"
	@go tool cover -func=$(COVER_PROFILE) | grep total:

coverage-html: coverage
	@echo "==> Generating HTML coverage report: $(COVER_HTML)"
	@go tool cover -html=$(COVER_PROFILE) -o $(COVER_HTML)
	@echo "Open $(COVER_HTML) in your browser to view detailed coverage."

.PHONY: clean

clean:
	@echo "==> Cleaning test and coverage artifacts"
	@rm -f coverage.out coverage.html
	@rm -f coverage_unit.out coverage_integration.out
	@rm -f *.test
	@find . -type f -name '*.test' -delete 2>/dev/null || true
	@echo "Clean complete."