# Тесты

[Документация](README.md#документация)

[English](../en/testing.md) · **Русский** · [简体中文](../zh/testing.md)

## Локальные проверки

Установите [инструменты разработки](development.md#разработка-фронтенда) и выполните команды из корня репозитория.

```sh
pnpm install --frozen-lockfile
make check
```

`make test` запускает быстрые тесты. `make build` собирает приложение.

## Интеграционные и браузерные тесты

Запустите Docker и выполните команды.

```sh
make test-catalog-compose
pnpm --dir apps/web exec playwright install chromium
make test-e2e
```

- **Go Compose** проверяет миграции, MinIO и CLI. Порт 13004. [Исходник Go-теста](../../apps/backend/tests/integration/compose_test.go)
- **Playwright** проверяет загрузку каталога и офлайн-режим. Порт 13003. Если в Linux не хватает системных библиотек, добавьте `--with-deps` при установке Chromium. [Браузерный сценарий](../../apps/web/tests/e2e/catalog.spec.ts)

Оба набора поднимают временный стек с синтетическими данными. Порт можно поменять через `TEST_WEB_PORT`. При сбое браузерный тест оставляет логи и трассировку в `apps/web/test-results/`.

Для линтинга используйте `make lint-go` и `make lint-sql`. После правок protobuf установите Buf и [генераторы](../../proto/buf.gen.yaml), затем запустите `(cd proto && buf lint && buf generate)`.

<a name="verify-in-a-browser"></a>

## Проверка работающего сайта

1. Откройте сайт в новом профиле. В DevTools проверьте, что `/api/catalog/version` и `/api/catalog/snapshot` вернули HTTP 200, а `document.documentElement.dataset.offline` принимает значение `"ready"`.
2. Включите **Offline** в **Network** и откройте `/element/fe` в той же вкладке. Убедитесь, что фото загрузилось. Если в коллекции есть спектр, проверьте график и скачивание XML.
