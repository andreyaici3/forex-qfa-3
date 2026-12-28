.PHONY: migrate-create migrate-up migrate-down migrate-version swagger migrate-force frontend-install frontend-build build-binary build-binary-debug build-all docker-build docker-save

MIGRATIONS_DIR := internal/migrations
FRONTEND_DIR := frontend
WEB_DIST := internal/web/dist
YARN ?= corepack yarn
IMAGE_NAME ?= forex-qfa-api
VERSION ?= latest
GOARCH ?= amd64
IMAGE := $(IMAGE_NAME):$(VERSION)

# Build flags: trimpath stabilizes paths, -s -w strips symbols/DWARF, and
# nomsgpack drops Gin's msgpack binding so the mongo driver (pulled in by
# Gin's BSON binding) is not linked in.
BUILD_TAGS ?= nomsgpack
BUILD_LDFLAGS ?= -s -w -buildid=

frontend-install:
	cd $(FRONTEND_DIR) && $(YARN) install

# Build the React frontend into internal/web/dist so it can be embedded in the
# single Go binary.
frontend-build:
	cd $(FRONTEND_DIR) && $(YARN) build --outDir ../$(WEB_DIST) --emptyOutDir

# Build frontend + one stripped Linux binary containing the embedded SPA.
build-binary: frontend-build
	@mkdir -p bin
	CGO_ENABLED=0 GOOS=linux GOARCH=$(GOARCH) go build \
		-tags "$(BUILD_TAGS)" \
		-ldflags "$(BUILD_LDFLAGS)" \
		-trimpath \
		-o bin/api ./cmd/api

# Alias: build frontend and the production binary in one command.
build-all: build-binary

# Build a binary without stripping, useful for debugging crashes locally.
build-binary-debug: frontend-build
	@mkdir -p bin
	CGO_ENABLED=0 GOOS=linux GOARCH=$(GOARCH) go build \
		-tags "$(BUILD_TAGS)" \
		-o bin/api-debug ./cmd/api

# Print the size of the current binary.
size:
	@ls -la bin/api 2>/dev/null || echo "bin/api not built yet"

docker-build: build-binary
	docker build --platform linux/$(GOARCH) -t $(IMAGE) .

docker-save: docker-build
	@mkdir -p dist
	docker save $(IMAGE) -o dist/$(subst /,_,$(IMAGE_NAME))-$(VERSION).tar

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
