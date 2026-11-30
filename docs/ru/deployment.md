# Развёртывание на Linux-сервере

[Документация](README.md#документация)

[English](../en/deployment.md) · **Русский** · [简体中文](../zh/deployment.md)

Понадобятся Docker Engine с Compose 2.23.1+, домен и отдельный смонтированный диск. В примере HTTPS-прокси работает на том же сервере. Направьте домен на сервер и откройте входящие TCP-порты 80 и 443. Перед сборкой задайте `VITE_SITE_URL` в окружении Compose. Этот адрес используется в sitemap, robots.txt и превью ссылок. [Docker Compose в продакшене](https://docs.docker.com/compose/how-tos/production/)

Публичные значения по умолчанию лежат в `apps/web/.env`. Для локальной сборки Vite переопределите их в `apps/web/.env.local`, для сборки образа задайте их в файле окружения Compose. Заголовок сайта задают `VITE_SITE_TITLE_EN`, `VITE_SITE_TITLE_RU` и `VITE_SITE_TITLE_ZH`, название коллекции — `VITE_COLLECTION_NAME_EN`, `VITE_COLLECTION_NAME_RU` и `VITE_COLLECTION_NAME_ZH`. После изменения пересоберите веб-образ. Секреты храните вне `VITE_*`. [Переменные окружения Vite](https://vite.dev/guide/env-and-mode.html)

## Диск и учётные данные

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
CATALOG_IMAGE_TAG=v1.0.8
WEB_PORT=3003
```

Конфигурация монтирует существующие дочерние каталоги `postgres` и `minio` внутри `CATALOG_DATA_DIR`. При инициализации пустого каталога данных образ PostgreSQL выполняет `deploy/postgres.sql` и создаёт роль API с доступом на чтение. Если диск используют другие проекты, выделите каждому свой каталог. PostgreSQL и S3 не публикуют порты на хосте. [Продакшен-конфигурация](../../deploy/prod/docker-compose.yml) · [Параметры bind mount](https://docs.docker.com/reference/compose-file/services/#volumes) · [Инициализация образа PostgreSQL](https://hub.docker.com/_/postgres)

<a name="production-compose"></a>

## Сборка и запуск сервисов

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

## Подключите HTTPS перед nginx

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

Проверьте работу сайта по HTTPS и офлайн. [Проверка в браузере](testing.md#verify-in-a-browser)

Если в журнале nginx виден только адрес прокси, лимиты API на IP будут общими для его клиентов. Подключите в `/etc/nginx/conf.d/` конфигурацию для чтения с `real_ip_header X-Forwarded-For;` и укажите в `set_real_ip_from` точный адрес доверенного прокси, который видит nginx. Оставьте порт сайта доступным только через loopback. Убедитесь, что посетитель не может подменить IP своим заголовком. Для медиа nginx использует отдельный кеш, и на них не действуют лимиты RPC. [Заголовки Caddy](https://caddyserver.com/docs/caddyfile/directives/reverse_proxy#defaults) · [Модуль real IP в nginx](https://nginx.org/en/docs/http/ngx_http_realip_module.html)

## Проверка отката миграции

Запустите `make test-catalog-compose`, чтобы проверить `migrate down` на временной базе. У каждой SQL-миграции есть парный файл `.down.sql`. [Интеграционные тесты](testing.md)
