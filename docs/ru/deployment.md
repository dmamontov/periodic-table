# Развёртывание на Linux-сервере

[Документация](README.md#документация)

[English](../en/deployment.md) · **Русский** · [简体中文](../zh/deployment.md)

Установите на Linux-сервер Docker с Compose 2.23.1+, Make и OpenSSL. Направьте домен на сервер и клонируйте репозиторий.

## 1. Подготовьте диск

Для нового стенда смонтируйте отдельный диск в `/srv/data` и настройте монтирование при загрузке. Выполните команды из корня репозитория. При обновлении используйте текущие каталоги данных и секреты.

```sh
(
  set -eu
  mountpoint -q /srv/data
  sudo install -d -m 0750 /srv/data/periodic-table/postgres
  sudo install -d -m 0750 -o 65532 -g 65532 /srv/data/periodic-table/minio
  sudo install -d -m 0700 -o "$(id -u)" -g "$(id -g)" /etc/periodic
  mkdir -m 0700 /etc/periodic/secrets
  umask 022
  for name in postgres-owner postgres-reader minio-root; do
    openssl rand -hex 32 > "/etc/periodic/secrets/$name"
  done
  for role in reader writer; do
    secret=$(openssl rand -hex 20)
    printf '[default]\naws_access_key_id = catalog-%s\naws_secret_access_key = %s\n' \
      "$role" "$secret" > "/etc/periodic/secrets/s3-$role.aws"
  done
  install -m 0600 deploy/prod/env.example /etc/periodic/compose.env
)
```

В `/etc/periodic/compose.env` задайте `CATALOG_DATA_DIR=/srv/data/periodic-table`, тег релиза в `CATALOG_IMAGE_TAG` и HTTPS-адрес в `VITE_SITE_URL`. При необходимости измените `WEB_PORT`. Заголовок сайта и название коллекции заданы в [apps/web/.env](../../apps/web/.env).

## 2. Соберите и запустите

```sh
mountpoint -q /srv/data && make prod-config && make prod-build && make prod-up
make prod-ps
```

Compose применит миграции и подготовит MinIO. Если запуск не удался, посмотрите `make prod-logs`.

## 3. Включите HTTPS

Откройте TCP-порты 80 и 443. На том же сервере добавьте этот блок в Caddy, указав свой домен и порт.

```caddyfile
table.example.com {
    reverse_proxy 127.0.0.1:3003
}
```

```sh
sudo caddy validate --config /etc/caddy/Caddyfile
sudo systemctl reload caddy
```

Сохраняйте заголовки кеширования nginx. В Nginx Proxy Manager выключите **Cache Assets** для сайта. [Проверка в браузере](testing.md#verify-in-a-browser)

<a name="production-compose"></a>

## Команды для сервера

Определите `pc` в том же терминале перед работой с коллекцией, S3 или резервной копией.

```sh
pc() {
  docker compose -p periodic-prod --env-file /etc/periodic/compose.env \
    -f deploy/prod/docker-compose.yml "$@"
}
```

Если сбой S3 прервал инициализацию, восстановите доступ и выполните `pc run -T --rm --no-deps catalog-init migrate up`. Если в журнале nginx виден только IP прокси, настройте [модуль real IP](https://nginx.org/en/docs/http/ngx_http_realip_module.html) для доверенного адреса прокси, чтобы лимиты API действовали на каждого клиента.
