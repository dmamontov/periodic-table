# Развёртывание и обслуживание Periodic Table

[English](catalog-deployment.md) · Русский · [简体中文](catalog-deployment.zh.md)

Запустите каталог на ноутбуке или на одном Linux-сервере. nginx отдаёт сборку Vue и передаёт запросы gRPC-Web и медиа в Go. PostgreSQL хранит версии каталога, а MinIO предоставляет S3 для фотографий, спектров и изображений кристаллических решёток.

## Содержание

- [Локальный запуск](#локальный-запуск)
- [Тесты](#тесты)
- [Данные коллекции вне Git](#данные-коллекции-вне-git)
- [Развёртывание на Linux-сервере](#развёртывание-на-linux-сервере)
- [Перенос бакета S3](#перенос-бакета-s3)
- [Резервное копирование и восстановление](#резервное-копирование-и-восстановление)

## Локальный запуск

Установите Docker с плагином Compose 2.23.1+. Клонируйте репозиторий и запустите локальный стенд. [Установка Docker Compose](https://docs.docker.com/compose/install/)

```sh
git clone https://github.com/dmamontov/periodic-table.git
cd periodic-table
docker compose -f deploy/local/docker-compose.yml up -d --build --wait
docker compose -f deploy/local/docker-compose.yml ps -a
curl --fail --silent --output /dev/null http://localhost:3003/
```

Откройте [localhost:3003](http://localhost:3003). В пустой базе [миграция справочника](../apps/backend/migrations/000002_seed_public_catalog.up.sql) создаёт записи для 118 элементов, 354 перевода, изотопы, данные о странах-производителях и манифест публичных медиа. PostgreSQL хранит типизированные строки. Go собирает protobuf-ответ v1 для gRPC-Web в памяти. Задача `catalog-init` загружает публичные файлы, проверяет их хеши в S3 и активирует справочник. На новом стенде коллекция пуста. В выводе Compose у `catalog-init` ожидается код завершения 0. Если версия уже активна, она продолжит работать.

```sh
docker compose -f deploy/local/docker-compose.yml logs --tail=100 catalog-init api
docker compose -f deploy/local/docker-compose.yml exec -T postgres psql -U catalog_owner -d catalog -Atc \
  'SELECT a.version_id, (SELECT count(*) FROM elements WHERE version_id = a.version_id) FROM active_catalog a'
docker compose -f deploy/local/docker-compose.yml exec -T api wget -q -O /dev/null http://127.0.0.1:8080/readyz
```

Команда `docker compose -f deploy/local/docker-compose.yml down` останавливает стенд и сохраняет тома. Если порт 3003 занят, задайте `WEB_PORT=3303`. Те же операции доступны через `make local-up`, `make local-ps`, `make local-logs` и `make local-down`.

### Разработка фронтенда

Установите Node.js 22.18 или новее, pnpm 10.17.1 и Go 1.24.2 или новее. Оставьте стенд запущенным и поднимите Vite из другого терминала.

```sh
pnpm install --frozen-lockfile
CATALOG_API_URL=http://localhost:3003 pnpm dev
```

Откройте [localhost:5173](http://localhost:5173) для разработки с горячей перезагрузкой. Service worker и офлайн-кеш проверяйте на сборке nginx на порту 3003. Веб-контейнер запускает nginx. Node и Go используются на этапе сборки образа.

Код Go находится в [`apps/backend`](../apps/backend). В `internal/delivery` лежат обработчики gRPC-Web и HTTP. В `internal/usecases/catalog` находятся инициализация публичного каталога и сохранение правок владельца. Репозитории PostgreSQL и S3 находятся в `internal/repository`, структура пакетов повторяется в тестах под [`apps/backend/tests`](../apps/backend/tests).

## Тесты

Выполните команды из корня репозитория. CI проверяет типы, правила ESLint и пороги покрытия Vitest. Для Go CI запускает тесты с детектором гонок и `go vet`. CI также проверяет Go-код с помощью golangci-lint 2.13.0, а миграции PostgreSQL с помощью Squawk 2.68.0. Добавьте обе утилиты в PATH, чтобы запустить те же проверки локально. [golangci-lint](https://golangci-lint.run/docs/welcome/install/local/) · [Squawk](https://squawkhq.com/docs/)

При изменении контракта protobuf установите Buf и три генератора из [buf.gen.yaml](../proto/buf.gen.yaml), затем обновите клиенты Go и TypeScript.

```sh
pnpm check
pnpm build
(cd apps/backend && go test -race -coverpkg=./internal/...,./migrations ./tests/... && go vet ./...)
make lint-go
make lint-sql
(cd proto && buf lint && buf generate)
```

### Сквозной тест PostgreSQL, S3 и браузера

Скрипт публикует **синтетическую** коллекцию и возвращает публичную версию справочника. Используйте отдельный временный проект Compose, чтобы не менять рабочие стенды. Установите Playwright за пределами репозитория. В Linux добавьте системные зависимости Chromium через `playwright install --with-deps chromium`, как в CI.

```sh
browser_tools=$(mktemp -d)
npm install --prefix "$browser_tools" --no-save playwright@1.56.1
"$browser_tools/node_modules/.bin/playwright" install chromium

export COMPOSE_PROJECT_NAME=periodic-browser-test WEB_PORT=3303
export SITE_URL=http://localhost:3303
export PLAYWRIGHT_MODULE="$browser_tools/node_modules/playwright"

sh tests/e2e/catalog-compose-test.sh --fresh
docker compose -f deploy/local/docker-compose.yml down --volumes
unset COMPOSE_PROJECT_NAME WEB_PORT SITE_URL PLAYWRIGHT_MODULE
```

После установки Playwright команда `PLAYWRIGHT_MODULE="$browser_tools/node_modules/playwright" make test-e2e` запускает тот же тест и удаляет его временный проект. Если порт 13003 занят, задайте `TEST_WEB_PORT`.

Скрипт запускает миграции при неактивном каталоге, проверяет отказ при недоступном S3 и успешный повтор инициализации. Дальше он сохраняет и редактирует образец коллекции и запись вишлиста, проверяет отмену и сбой S3, затем тестирует gRPC-Web, офлайн-маршруты, исходный XML и лимиты API. Для ручной проверки откройте собранный сайт в новом профиле браузера. В DevTools найдите POST-запросы к `/api/catalog/version` и `/api/catalog/snapshot`. Проверьте, что у ответов тип `application/grpc-web+proto`. Дождитесь, пока `document.documentElement.dataset.offline` вернёт `"ready"`. Включите Offline в DevTools, откройте `/element/fe` и проверьте фото. На тестовом каталоге с замером откройте `/collection`, проверьте график и скачайте исходный XML. [Workflow CI](../.github/workflows/ci.yml)

## Данные коллекции вне Git

Храните замеры, учётные данные и резервные копии вне репозитория. Публичный API включает сохранённые образцы и записи вишлиста, чтобы сайт работал офлайн.

Запустите локальный стек и откройте CLI владельца в терминале.

```sh
docker compose -f deploy/local/docker-compose.yml run --rm --no-deps catalog-init collection Fe
docker compose -f deploy/local/docker-compose.yml run --rm --no-deps catalog-init wishlist Fe
```

Опустите символ, чтобы выбрать элемент в форме. Для текстовых подсказок добавьте `--accessible`. Форма коллекции загружает текущий образец. В форме вишлиста можно добавить вариант или выбрать существующий. После подтверждения команда сохранит изменения в PostgreSQL и активирует версию каталога, которую браузер сможет скачать для офлайна. На сервере вместо локальной команды Compose используйте функцию `pc` ниже.

Чтобы прикрепить замер, смонтируйте исходный XML только для чтения и укажите его путь внутри контейнера в поле спектра.

```sh
docker compose -f deploy/local/docker-compose.yml run --rm --no-deps \
  -v "/absolute/path/measurement.xml:/input/measurement.xml:ro" \
  catalog-init collection U
```

Перед сохранением CLI проверяет XML и его контрольную сумму в MinIO. Оставьте поле спектра пустым, чтобы сохранить текущий замер. В PostgreSQL хранится ссылка на объект, а браузер строит график по исходному XML.

## Развёртывание на Linux-сервере

Понадобятся Docker Engine с Compose 2.23.1+, домен и отдельный смонтированный диск. В примере HTTPS-прокси работает на том же сервере. Направьте домен на сервер и откройте входящие TCP-порты 80 и 443. Перед сборкой задайте `VITE_SITE_URL` в окружении Compose. Этот адрес используется в sitemap, robots.txt и превью ссылок. [Docker Compose в продакшене](https://docs.docker.com/compose/how-tos/production/)

Публичные значения по умолчанию лежат в `apps/web/.env`. Для локальной сборки Vite переопределите их в `apps/web/.env.local`, для сборки образа задайте их в файле окружения Compose. Заголовок сайта задают `VITE_SITE_TITLE_EN`, `VITE_SITE_TITLE_RU` и `VITE_SITE_TITLE_ZH`, название коллекции — `VITE_COLLECTION_NAME_EN`, `VITE_COLLECTION_NAME_RU` и `VITE_COLLECTION_NAME_ZH`. После изменения пересоберите веб-образ. Секреты храните вне `VITE_*`. [Переменные окружения Vite](https://vite.dev/guide/env-and-mode.html)

### Диск и учётные данные

Пример использует существующую точку монтирования `/srv/data`. Настройте подключение диска при загрузке сервера. Следующая проверка прерывает запуск, если диск не смонтирован. Для работающего сервера сохраните текущие пути и учётные данные. При переезде на другой диск восстановите дамп PostgreSQL и соответствующую копию S3 на новом диске, проверьте стек и переключите трафик. Если указать пустой каталог, PostgreSQL создаст новую базу.

```sh
mountpoint -q /srv/data || { echo 'Mount the data disk at /srv/data first' >&2; exit 1; }
findmnt --target /srv/data
sudo install -d -m 0750 /srv/data/periodic-table/postgres
sudo install -d -m 0750 -o 65532 -g 65532 /srv/data/periodic-table/minio
sudo install -d -m 0700 -o "$(id -u)" -g "$(id -g)" /etc/periodic
```

Для новой установки создайте файлы паролей PostgreSQL и администратора MinIO. Доступ к каталогу нужен только вашей учётной записи. Compose монтирует каждый файл в тот контейнер, который его использует. [Секреты Compose](https://docs.docker.com/compose/how-tos/use-secrets/)

```sh
mkdir -m 0700 /etc/periodic/secrets
(
    umask 022
    openssl rand -hex 32 > /etc/periodic/secrets/postgres-owner
    openssl rand -hex 32 > /etc/periodic/secrets/postgres-reader
    openssl rand -hex 32 > /etc/periodic/secrets/minio-root
)
install -m 0600 deploy/prod/env.example /etc/periodic/compose.env
```

Создайте `s3-reader.aws` и `s3-writer.aws` с разными парами ключей. В каждом файле нужна секция `[default]` с полями `aws_access_key_id` и `aws_secret_access_key`. Перед миграциями задача `s3-init` создаст бакет и назначит две политики MinIO. Задайте монтируемым файлам режим `0644` внутри защищённого каталога и включите его в резервную копию. [Образ MinIO](https://images.chainguard.dev/directory/image/minio/overview)

Настройте `/etc/periodic/compose.env` под свой сервер.

```dotenv
CATALOG_DATA_DIR=/srv/data/periodic-table
CATALOG_SECRETS_DIR=/etc/periodic/secrets
CATALOG_IMAGE_TAG=v1.0.5
WEB_PORT=3003
```

Конфигурация монтирует существующие дочерние каталоги `postgres` и `minio` внутри `CATALOG_DATA_DIR`. При инициализации пустого каталога данных образ PostgreSQL выполняет `deploy/postgres.sql` и создаёт роль API с доступом на чтение. Если диск используют другие проекты, выделите каждому свой каталог. PostgreSQL и S3 не публикуют порты на хосте. [Продакшен-конфигурация](../deploy/prod/docker-compose.yml) · [Параметры bind mount](https://docs.docker.com/reference/compose-file/services/#volumes) · [Инициализация образа PostgreSQL](https://hub.docker.com/_/postgres)

### Запустите первый релиз

Переключитесь на нужную ревизию и задайте её тег или коммит в `CATALOG_IMAGE_TAG`. Для новой установки запустите сервис с пустой базой PostgreSQL и пустым каталогом данных MinIO. Для проверки, сборки и запуска можно использовать `make prod-config`, `make prod-build` и `make prod-up`.

```sh
pc() {
  docker compose -p periodic-prod --env-file /etc/periodic/compose.env \
    -f deploy/prod/docker-compose.yml "$@"
}
mountpoint -q /srv/data || exit 1
pc config --quiet
pc build web api catalog-init
pc up -d --no-build --wait
pc ps -a
pc logs --tail=100 catalog-init api
pc exec -T api wget -q -O /dev/null http://127.0.0.1:8080/readyz
curl --fail --silent --output /dev/null http://127.0.0.1:3003/
```

Когда PostgreSQL и S3 будут готовы, выполните `pc run -T --rm --no-deps catalog-init migrate up`. При старте стека Compose запускает эту же команду. Она применяет SQL-миграции, загружает и проверяет публичные файлы в S3 и активирует справочник в базе без активной версии. Если S3 стал недоступен после фиксации SQL, восстановите доступ и запустите команду ещё раз.

### Подключите HTTPS перед nginx

Прокси должен соблюдать заголовки Cache-Control для `/`, `/index.html` и `/sw.js`. В Nginx Proxy Manager выключите **Cache Assets** для этого хоста. Политику кэширования файлов с версией в имени задаёт веб-контейнер.

Установите Caddy на сервере и добавьте блок в Caddyfile и замените `table.example.com` своим доменом. Запросы сайта, обоих методов gRPC-Web и медиа пойдут через один origin. Проверьте DNS и конфигурацию, затем перезагрузите Caddy. [Пример обратного прокси Caddy](https://caddyserver.com/docs/quick-starts/reverse-proxy)

```caddyfile
table.example.com {
    reverse_proxy 127.0.0.1:3003
}
```

```sh
sudo caddy validate --config /etc/caddy/Caddyfile
sudo systemctl reload caddy
curl --fail --silent --output /dev/null https://table.example.com/
```

Проверьте работу сайта по HTTPS и офлайн. Если в журнале nginx виден только адрес прокси, лимиты API на IP будут общими для его клиентов. Подключите в `/etc/nginx/conf.d/` конфигурацию для чтения с `real_ip_header X-Forwarded-For;` и укажите в `set_real_ip_from` точный адрес доверенного прокси, который видит nginx. Оставьте порт сайта доступным только через loopback. Убедитесь, что посетитель не может подменить IP своим заголовком. Для медиа nginx использует отдельный кеш, и на них не действуют лимиты RPC. [Заголовки Caddy](https://caddyserver.com/docs/caddyfile/directives/reverse_proxy#defaults) · [Модуль real IP в nginx](https://nginx.org/en/docs/http/ngx_http_realip_module.html)

### Проверка отката миграции

Проверяйте `migrate down` на временной базе. У каждой SQL-миграции есть парный файл `.down.sql`.

## Перенос бакета S3

Публичные файлы лежат в [каталоге миграции справочника](../apps/backend/migrations/000002/media). [SQL-миграция данных](../apps/backend/migrations/000002_seed_public_catalog.up.sql) записывает их хеши, размеры и типы. Команда `migrate up` создаёт ключи `catalog/<sha256>` условной записью, затем считывает объекты и сверяет хеши. После прерывания повторный запуск использует уже загруженные файлы. Откат схемы или версии каталога оставляет объекты в S3, поскольку на них могут ссылаться другие версии. [Условная запись S3](https://docs.aws.amazon.com/AmazonS3/latest/userguide/conditional-writes.html) · [Контрольные суммы S3](https://docs.aws.amazon.com/AmazonS3/latest/userguide/checking-object-integrity-upload.html)

Анимации кристаллических решёток входят в сборку фронтенда. Workbox сохраняет их для просмотра офлайн.

Настройте два приватных подключения rclone к экземплярам MinIO с именами `catalog-old` и `catalog-new`. На целевом стеке запустите `s3-init` для создания бакета. Подставьте его имя в команды ниже. Первую копию можно сделать при работающем сайте. Перед последним проходом и проверкой приостановите редактирование коллекции и вишлиста.

```sh
rclone copy --metadata --immutable --dry-run catalog-old:catalog/catalog catalog-new:catalog/catalog
rclone copy --metadata --immutable catalog-old:catalog/catalog catalog-new:catalog/catalog
rclone check --download --one-way catalog-old:catalog/catalog catalog-new:catalog/catalog
```

Сверьте ключи и метаданные назначения с SQL-манифестом. В профиле AWS CLI укажите приватный endpoint, регион и path-style, если его требует провайдер. Подставьте свой целевой бакет и профиль. `rclone check --download` сверяет байты с источником. Следующий цикл проверяет метаданные и SHA-256 каждого ключа в опубликованных версиях каталога.

```sh
(
  set -eu
  verify_dir=$(mktemp -d)
  trap 'rm -r "$verify_dir"' EXIT
  manifest="$verify_dir/manifest"
  pc exec -T postgres psql -U catalog_owner -d catalog -At -F '|' -c \
    "SELECT DISTINCT m.sha256, m.bytes, m.content_type
       FROM media_objects m JOIN catalog_media cm ON cm.sha256 = m.sha256
       JOIN catalog_versions v ON v.id = cm.version_id
       WHERE v.published_at IS NOT NULL" > "$manifest"
  while IFS='|' read -r hash size mime; do
    actual=$(aws --profile catalog-new s3api get-object \
      --bucket catalog --key "catalog/$hash" \
      --query '[ContentLength, ContentType, Metadata.sha256]' --output text \
      "$verify_dir/object")
    expected=$(printf '%s\t%s\t%s' "$size" "$mime" "$hash")
    test "$actual" = "$expected" || { echo "Metadata mismatch: $hash" >&2; exit 1; }
    printf '%s  %s\n' "$hash" "$verify_dir/object" | sha256sum --check --status
  done < "$manifest"
)
```

Запустите отдельный Compose-проект со своим `CATALOG_DATA_DIR` и портом. Перед переключением трафика проверьте активную версию каталога и HTTPS в новом профиле браузера. Сохраните исходный бакет и доступ к нему до конца проверки. [Копирование rclone](https://rclone.org/commands/rclone_copy/) · [Проверка rclone](https://rclone.org/commands/rclone_check/)

## Резервное копирование и восстановление

Приостановите редактирование коллекции и вишлиста, пока сохраняете дамп и соответствующие объекты. Храните их на отдельном носителе. Формат custom PostgreSQL позволяет просматривать состав архива и восстанавливать его через `pg_restore`. Для восстановления всей базы скопируйте все ключи S3 с метаданными в резервный бакет. [PostgreSQL pg_dump](https://www.postgresql.org/docs/17/app-pgdump.html) · [PostgreSQL pg_restore](https://www.postgresql.org/docs/17/app-pgrestore.html)

```sh
umask 077
backup_dir=$(mktemp -d "$HOME/.periodic-backup.XXXXXX")
active=$(pc exec -T postgres psql -U catalog_owner -d catalog -Atc 'SELECT version_id FROM active_catalog')
printf '%s\n' "$active" > "$backup_dir/active-version"
pc exec -T postgres pg_dump -U catalog_owner -Fc catalog > "$backup_dir/catalog.pg.dump"
pc exec -T postgres pg_restore --list < "$backup_dir/catalog.pg.dump"
```

Создайте `/etc/periodic/restore.env` по примеру продакшена. Укажите новый каталог данных, отдельные учётные данные для резервного S3 или пустой бакет восстановления и свободный `WEB_PORT`. Запустите PostgreSQL и S3. Восстановите дамп в пустую инициализированную базу через `pg_restore --exit-on-error --no-owner --no-privileges`. Проверьте права роли чтения из скрипта инициализации PostgreSQL. Восстановите соответствующие объекты S3, сверьте их по инструкции выше, примените ожидающие миграции и запустите приложение. Проверьте активную версию и пройдите браузерный тест перед переключением трафика.

```sh
restore_pc() {
  docker compose -p periodic-restore --env-file /etc/periodic/restore.env \
    -f deploy/prod/docker-compose.yml "$@"
}
restore_pc up -d --wait postgres s3
restore_pc exec -T postgres pg_restore --exit-on-error --no-owner --no-privileges \
  -U catalog_owner -d catalog < "$backup_dir/catalog.pg.dump"
```
