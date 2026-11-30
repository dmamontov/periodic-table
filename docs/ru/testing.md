# Тесты

[Документация](README.md#документация)

[English](../en/testing.md) · **Русский** · [简体中文](../zh/testing.md)

## Проверка кода

Выполните команды из корня репозитория. CI проверяет типы, правила ESLint и пороги покрытия Vitest. Для Go CI запускает тесты с детектором гонок и `go vet`. CI также проверяет Go-код с помощью golangci-lint 2.13.0, а миграции PostgreSQL с помощью Squawk 2.68.0. Добавьте обе утилиты в PATH, чтобы запустить те же проверки локально. [golangci-lint](https://golangci-lint.run/docs/welcome/install/local/) · [Squawk](https://squawkhq.com/docs/)

```sh
pnpm check
pnpm build
(cd apps/backend && go test -race -coverpkg=./internal/...,./migrations ./tests/... && go vet ./...)
make lint-go
make lint-sql
```

## Генерация клиентов gRPC-Web

При изменении контракта protobuf установите Buf и три генератора из [buf.gen.yaml](../../proto/buf.gen.yaml), затем обновите клиенты Go и TypeScript.

```sh
(cd proto && buf lint && buf generate)
```

## Проверка каталога в Docker Compose

```sh
make test-catalog-compose
```

Go-тест `TestCatalogCompose` проверяет применение и откат SQL-миграций, активацию после сбоя загрузки в S3, правки коллекции и вишлиста, маршруты gRPC-Web и лимиты nginx. Тест использует порт 13004. Команда Make включает тег сборки `catalog_integration`. [Исходник Go-теста](../../apps/backend/tests/integration/compose_test.go)

## Браузерный тест и офлайн-режим

```sh
pnpm install --frozen-lockfile
pnpm --dir apps/web exec playwright install chromium
make test-e2e
```

Тест Playwright загружает каталог в Chromium, отключает сеть и проверяет открытие страниц по прямой ссылке, изображения, график спектра и скачивание исходного XML. Порт по умолчанию — 13003. CI устанавливает Chromium с флагом `--with-deps` и при сбое загружает трассировку и логи Compose. Для просмотра локальной трассировки запустите `pnpm --dir apps/web exec playwright show-trace test-results/TEST_DIRECTORY/trace.zip`. [Сценарий Playwright](../../apps/web/tests/e2e/catalog.spec.ts) · [Конфигурация CI](../../.github/workflows/ci.yml)

Каждый набор создаёт свой проект Compose и удаляет его вместе с томами. Оба используют синтетический образец и спектр. Если порт занят, задайте `TEST_WEB_PORT`.

<a name="verify-in-a-browser"></a>

## Проверка работающего сайта в браузере

1. Откройте сайт в новом профиле браузера. В панели **Network** найдите POST-запросы к `/api/catalog/version` и `/api/catalog/snapshot`. Убедитесь, что оба ответа имеют статус HTTP 200 и тип `application/grpc-web+proto`.
2. В **Console** дождитесь значения `"ready"` у `document.documentElement.dataset.offline`.
3. Включите режим **Offline** в панели **Network**. Не закрывая DevTools, откройте `/element/fe` в той же вкладке и проверьте фотографию. Если в коллекции есть спектр, откройте его элемент, проверьте график и скачайте XML.
