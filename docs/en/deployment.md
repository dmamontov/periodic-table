# Deploy on one Linux server

[Documentation](../README.md)

**English** · [Русский](../ru/deployment.md) · [简体中文](../zh/deployment.md)

Use a Linux server with Docker Engine, the Compose 2.23.1+ plugin, a domain and a separate mounted disk. Follow the sample with a reverse proxy on the same host. Point the domain at the server and allow inbound TCP 80 and 443. Set `VITE_SITE_URL` in the Compose environment before building. The sitemap, crawler instructions and sharing metadata use the same URL. [Docker Compose in production](https://docs.docker.com/compose/how-tos/production/)

Set the public defaults in `apps/web/.env`. Override them in `apps/web/.env.local` for a local Vite build or in the Compose environment file when building the image. Set `VITE_SITE_TITLE_EN`, `VITE_SITE_TITLE_RU` and `VITE_SITE_TITLE_ZH` for the localized site title. Use `VITE_COLLECTION_NAME_EN`, `VITE_COLLECTION_NAME_RU` and `VITE_COLLECTION_NAME_ZH` for the collection name. Rebuild the web image after changing these public values. Keep credentials out of `VITE_*`. [Vite environment variables](https://vite.dev/guide/env-and-mode.html)

## Prepare the data disk and credentials

This example uses an existing mount at `/srv/data`. Configure the disk to mount there on boot. The following check stops the launch if the disk is absent. For an existing deployment, keep the current data paths and credentials. To move existing data to another disk, restore a database dump and a matching S3 backup on the new disk, then verify the restored stack before switching over. Pointing the PostgreSQL service at an empty directory initializes a new database.

```sh
mountpoint -q /srv/data || { echo 'Mount the data disk at /srv/data first' >&2; exit 1; }
findmnt --target /srv/data
sudo install -d -m 0750 /srv/data/periodic-table/postgres
sudo install -d -m 0750 -o 65532 -g 65532 /srv/data/periodic-table/minio
sudo install -d -m 0700 -o "$(id -u)" -g "$(id -g)" /etc/periodic
```

For a new installation, create the PostgreSQL and MinIO administrator password files. Keep the directory accessible only to your operating account. Compose mounts each file into the container that uses it. [Compose secrets](https://docs.docker.com/compose/how-tos/use-secrets/)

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

Create `s3-reader.aws` and `s3-writer.aws` with different access keys and secrets. Use a `[default]` section with `aws_access_key_id` and `aws_secret_access_key`. Compose runs `s3-init` once before the catalog migrations to create the bucket and set the two MinIO policies. Set mode `0644` on those files inside the protected directory and include the directory in your backup. [MinIO image](https://images.chainguard.dev/directory/image/minio/overview)

Edit `/etc/periodic/compose.env` to match your host.

```dotenv
CATALOG_DATA_DIR=/srv/data/periodic-table
CATALOG_SECRETS_DIR=/etc/periodic/secrets
CATALOG_IMAGE_TAG=v1.0.8
WEB_PORT=3003
```

The production file mounts the `postgres` and `minio` directories under `CATALOG_DATA_DIR` without creating missing host directories. On an empty data directory, the PostgreSQL image runs `deploy/postgres.sql` to create the read-only API role. If the disk serves other projects, allocate a separate subdirectory for each one. PostgreSQL and S3 have no published host ports. [Production Compose file](../../deploy/prod/docker-compose.yml) · [Bind mount options](https://docs.docker.com/reference/compose-file/services/#volumes) · [PostgreSQL image initialization](https://hub.docker.com/_/postgres)

<a name="production-compose"></a>

## Build and start the services

Check out the revision you want to deploy and set `CATALOG_IMAGE_TAG` to its tag or commit. Start with an empty PostgreSQL database and MinIO data directory for a new deployment. You can run the build and start commands below through `make prod-config`, `make prod-build` and `make prod-up`.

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

Run `pc run -T --rm --no-deps catalog-init migrate up` after PostgreSQL and S3 are ready. Compose runs the same command when starting the stack. It applies the SQL, uploads and verifies the public migration assets in S3, then activates the public catalog if the database has no active version. If S3 becomes unavailable after the SQL commits, run the command again after restoring access.

## Put HTTPS in front of nginx

Keep the origin Cache-Control headers for `/`, `/index.html` and `/sw.js`. If you use Nginx Proxy Manager, leave **Cache Assets** off for this proxy host. The web container sets cache headers for versioned assets.

Install Caddy on the host and add a site block to its Caddyfile and replace `table.example.com` with your domain. Caddy forwards the site, both gRPC-Web methods and media through the same origin. Verify DNS, test the configuration and reload Caddy. [Caddy reverse proxy example](https://caddyserver.com/docs/quick-starts/reverse-proxy)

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

Check the HTTPS site with and without network access. [Browser verification](testing.md#verify-in-a-browser)

If nginx sees only the proxy IP in its access log, its per-IP API limits will apply to that shared address. Use a read-only nginx fragment in `/etc/nginx/conf.d/` to set `real_ip_header X-Forwarded-For;` and `set_real_ip_from` to the exact trusted peer address nginx sees. Keep the web port on loopback and confirm that a client-supplied header cannot spoof the address through your ingress. Media URLs use the separate nginx cache and do not share catalog RPC limits. [Caddy proxy headers](https://caddyserver.com/docs/caddyfile/directives/reverse_proxy#defaults) · [nginx real IP module](https://nginx.org/en/docs/http/ngx_http_realip_module.html)

## Test a migration downgrade

Run `make test-catalog-compose` to exercise `migrate down` on a disposable database. Each SQL migration has a paired `.down.sql` file. [Integration tests](testing.md)
