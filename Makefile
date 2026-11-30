SHELL := /bin/sh
.DEFAULT_GOAL := help

LOCAL_COMPOSE := docker compose -f deploy/local/docker-compose.yml
PROD_ENV ?= /etc/periodic/compose.env
PROD_COMPOSE := docker compose --env-file "$(PROD_ENV)" -f deploy/prod/docker-compose.yml

.PHONY: help local-up local-down local-ps local-logs build test check test-e2e test-catalog-compose lint-go lint-sql \
	prod-config prod-build prod-up prod-ps prod-logs

help:
	@printf '%s\n' \
		'Local    make local-up | local-down | local-ps | local-logs' \
		'Checks   make build | test | check | test-catalog-compose | test-e2e' \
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
	cd apps/backend && GOWORK=off golangci-lint run --build-tags catalog_integration

lint-sql:
	squawk --config apps/backend/migrations/.squawk.toml 'apps/backend/migrations/*.sql'

test-catalog-compose:
	cd apps/backend && go test -count=1 -timeout=15m -tags=catalog_integration -v ./tests/integration

test-e2e:
	pnpm --dir apps/web run test:e2e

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
