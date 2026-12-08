.DEFAULT_GOAL := dev

CATIOROS_DEV_PORT ?= 8080
CATIOROS_DEV_DB_PORT ?= 55432
CATIOROS_DEV_EMAIL ?= admin@example.test

DB_USER := catioros
DB_PASSWORD := catioros
DB_NAME := catioros
DB_ENV := POSTGRES_USER=$(DB_USER) POSTGRES_PASSWORD=$(DB_PASSWORD) POSTGRES_DB=$(DB_NAME)
COMPOSE := $(DB_ENV) CATIOROS_DEV_DB_PORT=$(CATIOROS_DEV_DB_PORT) docker compose --env-file /dev/null -f compose.dev.yaml
LOCAL_DB_URL := postgres://$(DB_USER):$(DB_PASSWORD)@127.0.0.1:$(CATIOROS_DEV_DB_PORT)/$(DB_NAME)?sslmode=disable
LOCAL_ENV := DATABASE_URL='$(LOCAL_DB_URL)' APP_URL=http://127.0.0.1:$(CATIOROS_DEV_PORT) PORT=$(CATIOROS_DEV_PORT) \
	DEV_LOGIN_EMAIL='$(CATIOROS_DEV_EMAIL)' BOOTSTRAP_ADMIN_EMAIL= STORAGE_BUCKET= UPLOAD_DIR=.data/uploads WEB_DIR=web/dist

.PHONY: dev db migrate web-build go-check test down

dev: migrate web-build
	@$(LOCAL_ENV) go run ./cmd/catioros

db:
	@$(COMPOSE) up -d --wait db

migrate: db
	@$(LOCAL_ENV) go run ./cmd/catioros migrate

web-build:
	pnpm --dir web install --frozen-lockfile
	pnpm --dir web build

go-check:
	@unformatted=$$(gofmt -l cmd internal) && { test -z "$$unformatted" || { printf '%s\n' "$$unformatted"; exit 1; }; }
	go vet ./...
	go test -race ./...

test: web-build go-check

down:
	@$(COMPOSE) down
