.PHONY: migrate-create migrate-up migrate-down migrate-version swagger migrate-force

MIGRATIONS_DIR := internal/migrations

# Load database credentials and safely build connection URL
define DB_MIGRATE
	@set -eu; \
	set -a; . ./.env; set +a; \
	: "$${DB_HOST:?DB_HOST is required}"; \
	: "$${DB_PORT:?DB_PORT is required}"; \
	: "$${DB_USER:?DB_USER is required}"; \
	: "$${DB_PASS:?DB_PASS is required}"; \
	: "$${DB_NAME:?DB_NAME is required}"; \
	DB_SSLMODE="$${DB_SSLMODE:-disable}"; \
	DB_URL=$$(python3 -c 'import os, urllib.parse; e=os.environ; user=urllib.parse.quote(e["DB_USER"], safe=""); password=urllib.parse.quote(e["DB_PASS"], safe=""); host=e["DB_HOST"]; port=e["DB_PORT"]; name=urllib.parse.quote(e["DB_NAME"], safe=""); ssl=urllib.parse.quote(e.get("DB_SSLMODE", "disable"), safe=""); print(f"postgres://{user}:{password}@{host}:{port}/{name}?sslmode={ssl}")'); \
	migrate -database "$$DB_URL" -path $(MIGRATIONS_DIR) $(1)
endef

# Create migration files. They live in internal/migrations so they are embedded
# into the binary; the app applies them automatically on startup.
migrate-create:
	@if [ -z "$(name)" ]; then \
		echo "Usage: make migrate-create name=create_users"; \
		exit 1; \
	fi
	migrate create -ext sql -dir $(MIGRATIONS_DIR) -seq $(name)

# Apply pending migrations manually (the app also does this on startup)
migrate-up:
	$(call DB_MIGRATE,up)

# Rollback one migration
migrate-down:
	$(call DB_MIGRATE,down 1)

# Show migration version
migrate-version:
	$(call DB_MIGRATE,version)

swagger:
	swag init -g cmd/api/main.go --parseInternal -o docs

migrate-force:
	@if [ -z "$(version)" ]; then \
		echo "Usage: make migrate-force version=1"; \
		exit 1; \
	fi
	$(call DB_MIGRATE,force $(version))
