# Локальный запуск

[Документация](README.md#документация)

[English](../en/development.md) · **Русский** · [简体中文](../zh/development.md)

Установите Docker с плагином Compose 2.23.1+. Клонируйте репозиторий и запустите локальный стенд. [Установка Docker Compose](https://docs.docker.com/compose/install/)

```sh
git clone https://github.com/dmamontov/periodic-table.git
cd periodic-table
docker compose -f deploy/local/docker-compose.yml up -d --build --wait
docker compose -f deploy/local/docker-compose.yml ps -a
curl --fail --silent --output /dev/null http://localhost:3003/
```

Откройте [localhost:3003](http://localhost:3003). В пустой базе [миграция справочника](../../apps/backend/migrations/000002_seed_public_catalog.up.sql) создаёт записи для 118 элементов, 354 перевода, изотопы, данные о странах-производителях и манифест публичных медиа. PostgreSQL хранит типизированные строки. Go собирает protobuf-ответ v1 для gRPC-Web в памяти. Задача `catalog-init` загружает публичные файлы, проверяет их хеши в S3 и активирует справочник. На новом стенде коллекция пуста. В выводе Compose у `catalog-init` ожидается код завершения 0. Если версия уже активна, она продолжит работать.

```sh
docker compose -f deploy/local/docker-compose.yml logs --tail=100 catalog-init api
docker compose -f deploy/local/docker-compose.yml exec -T postgres psql -U catalog_owner -d catalog -Atc \
  'SELECT a.version_id, (SELECT count(*) FROM elements WHERE version_id = a.version_id) FROM active_catalog a'
docker compose -f deploy/local/docker-compose.yml exec -T api wget -q -O /dev/null http://127.0.0.1:8080/readyz
```

Команда `docker compose -f deploy/local/docker-compose.yml down` останавливает стенд и сохраняет тома. Если порт 3003 занят, задайте `WEB_PORT=3303`. Те же операции доступны через `make local-up`, `make local-ps`, `make local-logs` и `make local-down`.

## Разработка фронтенда

Установите Node.js 22.18 или новее, pnpm 10.17.1 и Go 1.24.2 или новее. Оставьте стенд запущенным и поднимите Vite из другого терминала.

```sh
pnpm install --frozen-lockfile
CATALOG_API_URL=http://localhost:3003 pnpm dev
```

Откройте [localhost:5173](http://localhost:5173) для разработки с горячей перезагрузкой. Service worker и офлайн-кеш проверяйте на сборке nginx на порту 3003. Веб-контейнер запускает nginx. Node и Go используются на этапе сборки образа.

Код Go находится в [`apps/backend`](../../apps/backend). В `internal/delivery` лежат обработчики gRPC-Web и HTTP. В `internal/usecases/catalog` находятся инициализация публичного каталога и сохранение правок владельца. Репозитории PostgreSQL и S3 находятся в `internal/repository`, структура пакетов повторяется в тестах под [`apps/backend/tests`](../../apps/backend/tests).
