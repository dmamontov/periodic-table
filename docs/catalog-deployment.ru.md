# Развёртывание и обслуживание Periodic Table

[English](catalog-deployment.md) · Русский · [简体中文](catalog-deployment.zh.md)

Запустите каталог на ноутбуке или на одном Linux-сервере. nginx отдаёт сборку Vue и передаёт запросы gRPC-Web и медиа в Go. PostgreSQL хранит версии каталога, а SeaweedFS предоставляет S3 для фотографий, спектров и изображений кристаллических решёток.

## Содержание

- [Локальный запуск](#локальный-запуск)
- [Тесты](#тесты)
- [Данные коллекции вне Git](#данные-коллекции-вне-git)
- [Развёртывание на Linux-сервере](#развёртывание-на-linux-сервере)
- [Перенос бакета S3](#перенос-бакета-s3)
- [Резервное копирование и восстановление](#резервное-копирование-и-восстановление)

## Локальный запуск

Установите Docker с плагином Compose v2. Клонируйте репозиторий и запустите локальный стенд. [Установка Docker Compose](https://docs.docker.com/compose/install/)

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

Код Go находится в [`apps/backend`](../apps/backend). В `internal/delivery` лежат обработчики gRPC-Web и HTTP. В `internal/usecases/catalog` собраны сценарии импорта, публикации и экспорта. Репозитории PostgreSQL и S3 находятся в `internal/repository`, структура пакетов повторяется в тестах под [`apps/backend/tests`](../apps/backend/tests).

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

sh scripts/catalog-compose-test.sh --fresh
docker compose -f deploy/local/docker-compose.yml down --volumes
unset COMPOSE_PROJECT_NAME WEB_PORT SITE_URL PLAYWRIGHT_MODULE
```

После установки Playwright команда `PLAYWRIGHT_MODULE="$browser_tools/node_modules/playwright" make test-e2e` запускает тот же тест и удаляет его временный проект. Если порт 13003 занят, задайте `TEST_WEB_PORT`.

Скрипт запускает миграции при неактивном каталоге, проверяет отказ при недоступном S3 и успешный повтор инициализации. Дальше он проверяет импорт и экспорт, отказ публикации при сбое, gRPC-Web, офлайн-маршруты, исходный XML, лимиты API и выдачу медиа. Для ручной проверки откройте собранный сайт в новом профиле браузера. В DevTools найдите POST к `/api/catalog.v1.CatalogService/` с ответом типа `application/grpc-web+proto`. Дождитесь, пока `document.documentElement.dataset.offline` вернёт `"ready"`. Включите Offline в DevTools, откройте `/element/fe` и проверьте фото. На тестовом каталоге с замером откройте `/collection`, проверьте график и скачайте исходный XML. [Workflow CI](../.github/workflows/ci.yml)

## Данные коллекции вне Git

Храните записи образцов, историю приобретений, список желаний, замеры RadiaCode и дампы базы за пределами репозитория. Посетители могут скачать опубликованные записи через анонимный API для офлайн-работы. Личные заметки оставляйте за пределами публикуемой версии.

```sh
umask 077
export CATALOG_DRAFT_DIR="$HOME/.local/share/periodic-table/draft"
mkdir -p "$(dirname "$CATALOG_DRAFT_DIR")"
go run ./apps/backend/cmd/periodic catalog seed "$CATALOG_DRAFT_DIR"
```

Команда `catalog seed` создаёт новый черновик с редактируемым `catalog.json` и публичными медиа. Для работы с существующей коллекцией экспортируйте её версию в новый каталог через `periodic catalog export VERSION DIRECTORY` или возьмите переносимую резервную копию.

```sh
go run ./apps/backend/cmd/periodic spectrum /path/to/measurement.xml example-spectrum
go run ./apps/backend/cmd/periodic collection Fe
```

CLI проверяет замер и копирует исходный XML в `media/collection-spectra/`. Укажите `example-spectrum` в `collection.Fe.spectrum.id`, а в `filename` запишите имя для скачивания. Для фонового замера добавьте его XML и укажите имя файла без расширения в `backgroundSpectrumId`. Редактор открывает JSON выбранного элемента через `$VISUAL` или `$EDITOR`. Браузер строит график по тому же XML, который отдаёт ссылка скачивания.

### Проверка, импорт и публикация

Команды ниже обращаются к локальному стенду. На сервере замените `docker compose -f deploy/local/docker-compose.yml` на функцию `pc` из раздела о развёртывании.

```sh
docker compose -f deploy/local/docker-compose.yml run -T --rm --no-deps \
  --user "$(id -u):$(id -g)" -v "$CATALOG_DRAFT_DIR:/draft:ro" \
  catalog-init catalog validate /draft

version=$(docker compose -f deploy/local/docker-compose.yml run -T --rm --no-deps \
  --user "$(id -u):$(id -g)" -v "$CATALOG_DRAFT_DIR:/draft:ro" \
  catalog-init catalog import /draft)

docker compose -f deploy/local/docker-compose.yml run -T --rm --no-deps catalog-init catalog publish "$version"
```

Импортируйте `catalog.json` и медиа как один черновик. Повторный импорт возвращает тот же ID. Публикация проверяет объекты в S3 и меняет активную версию в транзакции PostgreSQL. Сохраните ID версии вместе с резервной копией. Для возврата к ранее опубликованной версии запустите `catalog rollback VERSION` через тот же CLI.

## Развёртывание на Linux-сервере

Понадобятся Docker Engine с Compose v2, домен и отдельный смонтированный диск. В примере HTTPS-прокси работает на том же сервере. Направьте домен на сервер и откройте входящие TCP-порты 80 и 443. Перед сборкой задайте адрес своего сайта в `apps/web/src/data/site-url.json` в форке. Он попадёт в sitemap и метаданные для превью ссылок. [Docker Compose в продакшене](https://docs.docker.com/compose/how-tos/production/)

### Диск и учётные данные

Пример использует существующую точку монтирования `/srv/data`. Настройте подключение диска при загрузке сервера. Следующая проверка прерывает запуск, если диск не смонтирован. Для работающего сервера сохраните текущие пути и учётные данные. При переезде на другой диск восстановите дамп PostgreSQL и соответствующую копию S3 на новом диске, проверьте стек и переключите трафик. Если указать пустой каталог, PostgreSQL создаст новую базу.

```sh
mountpoint -q /srv/data || { echo 'Mount the data disk at /srv/data first' >&2; exit 1; }
findmnt --target /srv/data
sudo install -d -m 0750 /srv/data/periodic-table/postgres /srv/data/periodic-table/s3
sudo install -d -m 0700 -o "$(id -u)" -g "$(id -g)" /etc/periodic
```

Установите OpenSSL и сгенерируйте секреты один раз для новой установки. Скрипту нужен новый целевой каталог. Продакшен-стек монтирует отдельные файлы для ролей PostgreSQL и S3. Храните их вне Git и включите в защищённую резервную копию сервера. [Секреты Compose](https://docs.docker.com/compose/how-tos/use-secrets/)

```sh
sh deploy/prod/create-secrets.sh /etc/periodic/secrets
install -m 0600 deploy/prod/env.example /etc/periodic/compose.env
```

Настройте `/etc/periodic/compose.env` под свой сервер.

```dotenv
CATALOG_DATA_DIR=/srv/data/periodic-table
CATALOG_SECRETS_DIR=/etc/periodic/secrets
CATALOG_IMAGE_TAG=v1.0.0
WEB_PORT=3003
```

Конфигурация монтирует существующие дочерние каталоги `postgres` и `s3` внутри `CATALOG_DATA_DIR`. PostgreSQL выполняет скрипт создания ролей при инициализации пустого каталога данных. Если диск используют другие проекты, выделите каждому свой каталог. PostgreSQL и S3 не публикуют порты на хосте. [Продакшен-конфигурация](../deploy/prod/docker-compose.yml) · [Параметры bind mount](https://docs.docker.com/reference/compose-file/services/#volumes) · [Инициализация образа PostgreSQL](https://hub.docker.com/_/postgres)

### Запустите первый релиз

Переключитесь на `v1.0.0` и запустите сервис с пустой базой PostgreSQL. Задайте `CATALOG_IMAGE_TAG=v1.0.0` для образов nginx, Go и задачи миграций. Для проверки, сборки и запуска можно использовать `make prod-config`, `make prod-build` и `make prod-up`.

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

### Откат публикации каталога

Чтобы снова активировать опубликованную версию каталога, выполните `pc run -T --rm --no-deps catalog-init catalog rollback VERSION`. Проверяйте `migrate down` на временной базе. У каждой SQL-миграции есть парный файл `.down.sql`.

## Перенос бакета S3

Публичные файлы лежат в [каталоге миграции справочника](../apps/backend/migrations/000002/media). [SQL-миграция данных](../apps/backend/migrations/000002_seed_public_catalog.up.sql) записывает их хеши, размеры и типы. Команда `migrate up` создаёт ключи `catalog/<sha256>` условной записью, затем считывает объекты и сверяет хеши. После прерывания повторный запуск использует уже загруженные файлы. Откат схемы или версии каталога оставляет объекты в S3, поскольку на них могут ссылаться другие версии. [Условная запись S3](https://docs.aws.amazon.com/AmazonS3/latest/userguide/conditional-writes.html) · [Контрольные суммы S3](https://docs.aws.amazon.com/AmazonS3/latest/userguide/checking-object-integrity-upload.html)

Для SeaweedFS и переезда между S3-провайдерами настройте приватные remotes rclone `catalog-old` и `catalog-new` с доступом к исходному и целевому бакетам. Создайте целевой бакет средствами провайдера. Подставьте его имя вместо `catalog`, если оно другое. Выполните первое копирование без остановки сайта. Перед финальным проходом остановите импорт и публикацию каталога, затем повторите копирование и проверку.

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

Задайте новые `S3_ENDPOINT` и `S3_BUCKET` в `/etc/periodic/compose.env`, подберите `AWS_REGION` и `S3_PATH_STYLE`. Обновите `s3-reader.aws` и `s3-writer.aws` в `CATALOG_SECRETS_DIR`. Для стороннего провайдера выдайте API права чтения, а задаче обслуживания права чтения и записи в префикс `catalog/` целевого бакета. Выполните `pc up -d --no-build --force-recreate --wait api catalog-init`, чтобы сервисы получили новые настройки. Экспортируйте активный каталог через CLI и проверьте HTTPS в новом профиле браузера. Сохраните прежний бакет и доступ к нему до завершения проверки. Если после возобновления публикаций потребуется откат, сперва скопируйте и проверьте недостающие ключи в старом бакете. [Копирование rclone](https://rclone.org/commands/rclone_copy/) · [Проверка rclone](https://rclone.org/commands/rclone_check/) · [Провайдер SeaweedFS](https://rclone.org/s3/#seaweedfs)

Для крупного разового переноса между бакетами Amazon S3 используйте Batch Copy с инвентаризацией или CSV-манифестом и проверьте отчёт о выполнении. Для переноса при продолжающейся записи в версионируемые бакеты AWS настройте Live Replication для новых объектов и Batch Replication для существующих. AWS DataSync подойдёт, если он поддерживает источник и назначение и нужна управляемая проверка переноса. [AWS Batch Copy](https://docs.aws.amazon.com/AmazonS3/latest/userguide/batch-ops-copy-object.html) · [AWS Batch Replication](https://docs.aws.amazon.com/AmazonS3/latest/userguide/s3-batch-replication-batch.html) · [Проверка AWS DataSync](https://docs.aws.amazon.com/datasync/latest/userguide/configure-data-verification-options.html)

## Резервное копирование и восстановление

Приостановите импорт и публикацию, пока сохраняете дамп и соответствующие объекты. Храните их на отдельном носителе. Формат custom PostgreSQL позволяет просматривать состав архива и восстанавливать его через `pg_restore`. Переносимый экспорт содержит одну версию каталога и проверяет SHA-256 при скачивании объектов. Для восстановления всей базы скопируйте все ключи S3 с метаданными в резервный бакет. [PostgreSQL pg_dump](https://www.postgresql.org/docs/17/app-pgdump.html) · [PostgreSQL pg_restore](https://www.postgresql.org/docs/17/app-pgrestore.html)

```sh
umask 077
backup_dir=$(mktemp -d "$HOME/.periodic-backup.XXXXXX")
active=$(pc exec -T postgres psql -U catalog_owner -d catalog -Atc 'SELECT version_id FROM active_catalog')
printf '%s\n' "$active" > "$backup_dir/active-version"
pc exec -T postgres pg_dump -U catalog_owner -Fc catalog > "$backup_dir/catalog.pg.dump"
pc exec -T postgres pg_restore --list < "$backup_dir/catalog.pg.dump"
pc run -T --rm --no-deps --user "$(id -u):$(id -g)" \
  -v "$backup_dir:/out" catalog-init catalog export "$active" /out/draft
```

Создайте `/etc/periodic/restore.env` по примеру продакшена. Укажите новый каталог данных, отдельные учётные данные для резервного S3 или пустой бакет восстановления и свободный `WEB_PORT`. Запустите PostgreSQL и S3. Восстановите дамп в пустую инициализированную базу через `pg_restore --exit-on-error --no-owner --no-privileges`. Проверьте права роли чтения из скрипта инициализации PostgreSQL. Восстановите соответствующие объекты S3, сверьте их по инструкции выше, примените ожидающие миграции и запустите приложение. Проверьте активную версию и пройдите браузерный тест перед переключением трафика. Если сохранился только переносимый черновик, импортируйте и опубликуйте его на новом стенде для восстановления этой версии.

```sh
restore_pc() {
  docker compose -p periodic-restore --env-file /etc/periodic/restore.env \
    -f deploy/prod/docker-compose.yml "$@"
}
restore_pc up -d --wait postgres s3
restore_pc exec -T postgres pg_restore --exit-on-error --no-owner --no-privileges \
  -U catalog_owner -d catalog < "$backup_dir/catalog.pg.dump"
```
