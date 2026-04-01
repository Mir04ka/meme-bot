include .env
export

export PROJECT_ROOT=$(shell pwd)

build:
	docker compose up --build

migrate-create:
	@if [ -z "$(name)" ]; then \
  		echo "name is required! Example: name=init"; \
  		exit 1; \
  	fi; \
	docker compose run --rm migrate \
		create \
		-ext sql \
		-dir /migrations \
		"$(name)"


migrate-up:
	@until docker compose run --rm migrate pg_isready -h postgres -U $$POSTGRES_USER; do sleep 1; \
	done
	@docker compose run --rm migrate \
		-path /migrations \
		-database ${DB_STRING} \
		up