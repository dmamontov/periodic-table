# Periodic Table deployment and maintenance

English · [Русский](catalog-deployment.ru.md) · [简体中文](catalog-deployment.zh.md)

Run the catalog on your laptop or on one Linux server. nginx serves the Vue build and proxies gRPC-Web and media to Go. PostgreSQL holds catalog versions, and MinIO provides the S3 endpoint for photos, spectra and crystal lattice images.

## Contents

- [Run locally](#run-locally)
- [Run the tests](#run-the-tests)
- [Keep collection data outside Git](#keep-collection-data-outside-git)
- [Deploy on one Linux server](#deploy-on-one-linux-server)
- [Move the S3 bucket](#move-the-s3-bucket)
- [Back up and restore](#back-up-and-restore)

## Run locally

Install Docker with the Compose 2.23.1+ plugin. Clone the repository and start the local stack. [Install Docker Compose](https://docs.docker.com/compose/install/)

```sh
git clone https://github.com/dmamontov/periodic-table.git
cd periodic-table
docker compose -f deploy/local/docker-compose.yml up -d --build --wait
docker compose -f deploy/local/docker-compose.yml ps -a
curl --fail --silent --output /dev/null http://localhost:3003/
```

Open [localhost:3003](http://localhost:3003). In a fresh database the [reference data migration](../apps/backend/migrations/000002_seed_public_catalog.up.sql) writes 118 elements, 354 translations, isotopes, producing countries and the public media manifest. PostgreSQL stores typed rows. Go assembles the v1 protobuf response in memory when serving gRPC-Web. The `catalog-init` job uploads the public media, verifies their hashes in S3, then activates the reference version. An empty collection is normal on this stack. `catalog-init` should exit with code 0. On an existing stack the active version stays in use.

```sh
docker compose -f deploy/local/docker-compose.yml logs --tail=100 catalog-init api
docker compose -f deploy/local/docker-compose.yml exec -T postgres psql -U catalog_owner -d catalog -Atc \
  'SELECT a.version_id, (SELECT count(*) FROM elements WHERE version_id = a.version_id) FROM active_catalog a'
docker compose -f deploy/local/docker-compose.yml exec -T api wget -q -O /dev/null http://127.0.0.1:8080/readyz
```

`docker compose -f deploy/local/docker-compose.yml down` stops the stack and keeps its volumes. Pick a different port with `WEB_PORT=3303` if port 3003 is in use. The corresponding Make targets are `make local-up`, `make local-ps`, `make local-logs` and `make local-down`.

### Work on the frontend

Install Node.js 22.18 or later, pnpm 10.17.1 and Go 1.24.2 or later. Leave the Compose stack running and start Vite in another terminal.

```sh
pnpm install --frozen-lockfile
CATALOG_API_URL=http://localhost:3003 pnpm dev
```

Open [localhost:5173](http://localhost:5173) for hot reload. Use the nginx build on port 3003 to test the service worker and offline caching. The web container runs nginx. Node and Go run during the image build.

Go code is in [`apps/backend`](../apps/backend). `internal/delivery` handles gRPC-Web and HTTP. `internal/usecases/catalog` coordinates public bootstrap and owner edits. `internal/repository` contains the PostgreSQL and S3 adapters. Go tests mirror the package paths under [`apps/backend/tests`](../apps/backend/tests).

## Run the tests

Run the following from the repository root. Frontend CI runs type checking, lint and the Vitest coverage thresholds. Go CI runs tests with the race detector and `go vet`. CI also checks Go code with golangci-lint 2.13.0 and PostgreSQL migrations with Squawk 2.68.0. Put both binaries on your PATH to reproduce the checks locally. [golangci-lint](https://golangci-lint.run/docs/welcome/install/local/) · [Squawk](https://squawkhq.com/docs/)

When you change the protobuf contract, install Buf and the three generators listed in [buf.gen.yaml](../proto/buf.gen.yaml), then regenerate both Go and TypeScript clients.

```sh
pnpm check
pnpm build
(cd apps/backend && go test -race -coverpkg=./internal/...,./migrations ./tests/... && go vet ./...)
make lint-go
make lint-sql
(cd proto && buf lint && buf generate)
```

### Test PostgreSQL, S3 and the browser together

The end-to-end test briefly publishes a **synthetic** collection and rolls back to the public reference version. Use a disposable Compose project and leave other stacks running. Install Playwright outside the checkout. On Linux install the Chromium system dependencies with `playwright install --with-deps chromium` as CI does.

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

With Playwright installed, `PLAYWRIGHT_MODULE="$browser_tools/node_modules/playwright" make test-e2e` runs the same test and cleans up its Compose project. Set `TEST_WEB_PORT` if port 13003 is in use.

The fresh test runs SQL with the catalog inactive, simulates an unavailable S3 endpoint, then retries bootstrap. It saves and edits a collection sample and a wishlist candidate, tests a cancelled edit and an unavailable S3 endpoint, then checks gRPC-Web, offline routes, original XML and API limits. For a manual check, visit the built site in a fresh browser profile. In DevTools, find the POST requests to `/api/catalog/version` and `/api/catalog/snapshot`. Check that the responses have content type `application/grpc-web+proto`. In the console, wait until `document.documentElement.dataset.offline` returns `"ready"`. Switch DevTools to Offline, then open `/element/fe` and check its photo. On a test catalog with a measurement, open `/collection`, render the chart and download its original XML. [CI workflow](../.github/workflows/ci.yml)

## Keep collection data outside Git

Keep measurements, credentials and backup files outside the checkout. The public API includes saved collection entries and wishlist candidates for offline use.

Start the local stack, then run the owner CLI in an interactive terminal.

```sh
docker compose -f deploy/local/docker-compose.yml run --rm --no-deps catalog-init collection Fe
docker compose -f deploy/local/docker-compose.yml run --rm --no-deps catalog-init wishlist Fe
```

Omit the symbol to select an element in the form. For screen-reader prompts, add `--accessible`. The collection form loads the current sample. The wishlist form lets you add a candidate or select one to edit. Review the confirmation before saving. Each save activates a new catalog version in PostgreSQL, which the browser can download for offline use. On the server, use the `pc` function below in place of the local Compose command.

To attach a measurement, mount the original XML read-only and enter its container path in the spectrum field.

```sh
docker compose -f deploy/local/docker-compose.yml run --rm --no-deps \
  -v "/absolute/path/measurement.xml:/input/measurement.xml:ro" \
  catalog-init collection U
```

The CLI checks the XML and its checksum in MinIO before saving the new catalog version. Leave the spectrum field blank to keep the existing measurement. The database stores its reference and the browser renders the chart from the original XML.

## Deploy on one Linux server

Use a Linux server with Docker Engine, the Compose 2.23.1+ plugin, a domain and a separate mounted disk. Follow the sample with a reverse proxy on the same host. Point the domain at the server and allow inbound TCP 80 and 443. Set `VITE_SITE_URL` in the Compose environment before building. The sitemap, crawler instructions and sharing metadata use the same URL. Install the host proxy before adding the site block below. [Docker Compose in production](https://docs.docker.com/compose/how-tos/production/)

Set the public defaults in `apps/web/.env`. Override them in `apps/web/.env.local` for a local Vite build or in the Compose environment file when building the image. Set `VITE_SITE_TITLE_EN`, `VITE_SITE_TITLE_RU` and `VITE_SITE_TITLE_ZH` for the localized site title. Use `VITE_COLLECTION_NAME_EN`, `VITE_COLLECTION_NAME_RU` and `VITE_COLLECTION_NAME_ZH` for the collection name. Rebuild the web image after changing these public values. Keep credentials out of `VITE_*`. [Vite environment variables](https://vite.dev/guide/env-and-mode.html)

### Prepare the data disk and credentials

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
CATALOG_IMAGE_TAG=v1.0.5
WEB_PORT=3003
```

The production file mounts the `postgres` and `minio` directories under `CATALOG_DATA_DIR` without creating missing host directories. On an empty data directory, the PostgreSQL image runs `deploy/postgres.sql` to create the read-only API role. If the disk serves other projects, allocate a separate subdirectory for each one. PostgreSQL and S3 have no published host ports. [Production Compose file](../deploy/prod/docker-compose.yml) · [Bind mount options](https://docs.docker.com/reference/compose-file/services/#volumes) · [PostgreSQL image initialization](https://hub.docker.com/_/postgres)

### Start the first release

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

### Put HTTPS in front of nginx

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

Check the HTTPS site in the browser using the online and offline steps above. If nginx sees only the proxy IP in its access log, its per-IP API limits will apply to that shared address. Use a read-only nginx fragment in `/etc/nginx/conf.d/` to set `real_ip_header X-Forwarded-For;` and `set_real_ip_from` to the exact trusted peer address nginx sees. Keep the web port on loopback and confirm that a client-supplied header cannot spoof the address through your ingress. Media URLs use the separate nginx cache and do not share catalog RPC limits. [Caddy proxy headers](https://caddyserver.com/docs/caddyfile/directives/reverse_proxy#defaults) · [nginx real IP module](https://nginx.org/en/docs/http/ngx_http_realip_module.html)

### Test a migration downgrade

Use a disposable database to test `migrate down`. Each SQL migration has a paired `.down.sql` file.

## Move the S3 bucket

Keep the public asset files in the [reference migration directory](../apps/backend/migrations/000002/media). The [paired SQL data migration](../apps/backend/migrations/000002_seed_public_catalog.up.sql) records their hashes, sizes and content types. `migrate up` writes the files to immutable `catalog/<sha256>` keys with conditional uploads, then reads them back to check their hashes. An interrupted run can reuse the files it already uploaded. SQL downgrades leave the S3 objects available to other versions. [S3 conditional writes](https://docs.aws.amazon.com/AmazonS3/latest/userguide/conditional-writes.html) · [S3 upload checksums](https://docs.aws.amazon.com/AmazonS3/latest/userguide/checking-object-integrity-upload.html)

Crystal-grid animations ship with the frontend and Workbox precaches them for offline browsing.

Configure private rclone remotes named `catalog-old` and `catalog-new` for the two MinIO instances. Run `s3-init` on the destination stack to create the bucket. Use the configured bucket name in the commands below. You can make the first copy while serving traffic. Pause collection and wishlist edits for the final copy and verification.

```sh
rclone copy --metadata --immutable --dry-run catalog-old:catalog/catalog catalog-new:catalog/catalog
rclone copy --metadata --immutable catalog-old:catalog/catalog catalog-new:catalog/catalog
rclone check --download --one-way catalog-old:catalog/catalog catalog-new:catalog/catalog
```

Compare the destination with the SQL manifest. Configure the destination AWS CLI profile with the private endpoint, the bucket's region and path-style addressing. Substitute your destination bucket and profile names. The loop verifies the destination metadata and SHA-256 for every key in a published catalog version. `rclone check --download` compares the wider prefix with the source.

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

Start a separate Compose project with its own `CATALOG_DATA_DIR` and port to verify the destination before switching traffic. Check the active catalog version and verify HTTPS in a fresh browser profile. Keep the source bucket and access to it through validation. [rclone copy](https://rclone.org/commands/rclone_copy/) · [rclone check](https://rclone.org/commands/rclone_check/)

## Back up and restore

Pause collection and wishlist edits while you capture a database dump and its S3 objects. Store both on a separate backup destination. Use the S3 copy procedure above to back up all keys with their metadata. PostgreSQL's custom format supports archive inspection and restore. [PostgreSQL pg_dump](https://www.postgresql.org/docs/17/app-pgdump.html) · [PostgreSQL pg_restore](https://www.postgresql.org/docs/17/app-pgrestore.html)

```sh
umask 077
backup_dir=$(mktemp -d "$HOME/.periodic-backup.XXXXXX")
active=$(pc exec -T postgres psql -U catalog_owner -d catalog -Atc 'SELECT version_id FROM active_catalog')
printf '%s\n' "$active" > "$backup_dir/active-version"
pc exec -T postgres pg_dump -U catalog_owner -Fc catalog > "$backup_dir/catalog.pg.dump"
pc exec -T postgres pg_restore --list < "$backup_dir/catalog.pg.dump"
```

Create `/etc/periodic/restore.env` from the production example. Use a new data directory, separate S3 backup credentials or an empty restore bucket, and an unused `WEB_PORT`. Start PostgreSQL and S3. Into the initialized, empty target database, run `pg_restore` with `--exit-on-error --no-owner --no-privileges`. Check that the restore owner and reader match the roles in the PostgreSQL init script. Restore the matching S3 objects, run the bucket checks above, apply pending migrations and start the app. Verify the active version and run the browser smoke check before changing live traffic.

```sh
restore_pc() {
  docker compose -p periodic-restore --env-file /etc/periodic/restore.env \
    -f deploy/prod/docker-compose.yml "$@"
}
restore_pc up -d --wait postgres s3
restore_pc exec -T postgres pg_restore --exit-on-error --no-owner --no-privileges \
  -U catalog_owner -d catalog < "$backup_dir/catalog.pg.dump"
```
