SHELL := /bin/sh
.DEFAULT_GOAL := help

LOCAL_COMPOSE := docker compose -f deploy/local/docker-compose.yml
PROD_ENV ?= /etc/periodic/compose.env
PROD_COMPOSE := docker compose --env-file "$(PROD_ENV)" -f deploy/prod/docker-compose.yml
TEST_WEB_PORT ?= 13003

.PHONY: help local-up local-down local-ps local-logs build test check test-e2e lint-go lint-sql \
	prod-config prod-build prod-up prod-ps prod-logs

help:
	@printf '%s\n' \
		'Local    make local-up | local-down | local-ps | local-logs' \
		'Checks   make build | test | check | test-e2e' \
		'Lint     make lint-go | lint-sql' \
		'Server   make prod-config | prod-build | prod-up | prod-ps | prod-logs' \
		'         Set PROD_ENV to select the server Compose environment file.'

local-up:
	$(LOCAL_COMPOSE) up -d --build --wait

local-down:
	$(LOCAL_COMPOSE) down

local-ps:
	$(LOCAL_COMPOSE) ps -a

local-logs:
	$(LOCAL_COMPOSE) logs --tail=100 -f

build:
	pnpm build
	cd apps/backend && go build -o /dev/null ./cmd/periodic

test:
	pnpm test
	cd apps/backend && go test ./...

check:
	pnpm check
	cd apps/backend && go test -race -coverpkg=./internal/...,./migrations ./tests/... && go vet ./...

lint-go:
	cd apps/backend && GOWORK=off golangci-lint run

lint-sql:
	squawk --config apps/backend/migrations/.squawk.toml 'apps/backend/migrations/*.sql'

test-e2e:
	@set -eu; \
	project="periodic-e2e-$$(date +%s)-$$$$"; \
	trap '$(LOCAL_COMPOSE) -p "$$project" down --volumes --rmi local' EXIT; \
	COMPOSE_PROJECT_NAME="$$project" WEB_PORT="$(TEST_WEB_PORT)" \
		SITE_URL="http://localhost:$(TEST_WEB_PORT)" sh tests/e2e/catalog-compose-test.sh --fresh

prod-config:
	$(PROD_COMPOSE) config --quiet

prod-build:
	$(PROD_COMPOSE) build

prod-up:
	$(PROD_COMPOSE) up -d --wait --no-build

prod-ps:
	$(PROD_COMPOSE) ps -a

prod-logs:
	$(PROD_COMPOSE) logs --tail=100 -f
