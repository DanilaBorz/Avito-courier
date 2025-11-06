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
