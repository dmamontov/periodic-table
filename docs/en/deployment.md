# Deploy on one Linux server

[Documentation](../README.md)

**English** · [Русский](../ru/deployment.md) · [简体中文](../zh/deployment.md)

On the Linux server, install Docker with Compose 2.23.1+, Make and OpenSSL. Point your domain at the server and clone the repository.

## 1. Prepare the data disk

For a new deployment, mount the separate disk at `/srv/data` and configure it to mount at boot. Run this from the repository root. For an upgrade, keep your current data directories and credentials.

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

In `/etc/periodic/compose.env`, set `CATALOG_DATA_DIR=/srv/data/periodic-table`, `CATALOG_IMAGE_TAG` to the release tag and `VITE_SITE_URL` to your HTTPS address. Adjust `WEB_PORT` if needed. The public title and collection name defaults live in [apps/web/.env](../../apps/web/.env).

## 2. Build and start

```sh
mountpoint -q /srv/data && make prod-config && make prod-build && make prod-up
make prod-ps
```

Compose runs the migrations and initializes MinIO. If startup fails, inspect `make prod-logs`.

## 3. Enable HTTPS

Open TCP 80 and 443. On the same host, add this site block to Caddy and replace the domain and port as needed.

```caddyfile
table.example.com {
    reverse_proxy 127.0.0.1:3003
}
```

```sh
sudo caddy validate --config /etc/caddy/Caddyfile
sudo systemctl reload caddy
```

Preserve nginx cache headers. If you use Nginx Proxy Manager, leave **Cache Assets** off for the site. [Browser verification](testing.md#verify-in-a-browser)

<a name="production-compose"></a>

## Server commands

Load `pc` in the same shell before running the collection, storage or backup commands.

```sh
pc() {
  docker compose -p periodic-prod --env-file /etc/periodic/compose.env \
    -f deploy/prod/docker-compose.yml "$@"
}
```

If an S3 outage interrupted initialization, restore access and run `pc run -T --rm --no-deps catalog-init migrate up`. If nginx logs only the proxy IP, configure its [real IP module](https://nginx.org/en/docs/http/ngx_http_realip_module.html) to trust the proxy address so API limits can apply per client.
