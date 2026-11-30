# Локальный запуск

[Документация](README.md#документация)

[English](../en/development.md) · **Русский** · [简体中文](../zh/development.md)

## Запуск сайта

Установите Git, Make и Docker с Compose 2.23.1+.

```sh
git clone https://github.com/dmamontov/periodic-table.git
cd periodic-table
make local-up
```

Откройте [localhost:3003](http://localhost:3003). Новый стек загрузит справочник и создаст пустую коллекцию. Если порт 3003 занят, задайте `WEB_PORT=3303 make local-up`.

- `make local-ps` показывает состояние контейнеров. Задача `catalog-init` должна завершиться с кодом 0.
- `make local-logs` показывает логи. `make local-down` останавливает сервисы и сохраняет тома.

## Разработка фронтенда

Установите Node.js 22.18+, pnpm 10.17.1 и Go 1.24.2+. Оставьте Compose запущенным и откройте второй терминал.

```sh
pnpm install --frozen-lockfile
CATALOG_API_URL=http://localhost:3003 pnpm dev
```

На [localhost:5173](http://localhost:5173) работает горячая перезагрузка. Офлайн-режим проверяйте на сайте из Compose. Если меняли `WEB_PORT`, укажите тот же порт в `CATALOG_API_URL`.
