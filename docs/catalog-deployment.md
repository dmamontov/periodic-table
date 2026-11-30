# Periodic Table deployment and maintenance

English · [Русский](catalog-deployment.ru.md) · [简体中文](catalog-deployment.zh.md)

Run the catalog on your laptop or on one Linux server. nginx serves the Vue build and proxies gRPC-Web and media to Go. PostgreSQL holds catalog versions, and SeaweedFS provides the S3 endpoint for photos, spectra and crystal lattice images.

## Contents

- [Run locally](#run-locally)
- [Run the tests](#run-the-tests)
- [Keep collection data outside Git](#keep-collection-data-outside-git)
- [Deploy on one Linux server](#deploy-on-one-linux-server)
- [Move the S3 bucket](#move-the-s3-bucket)
- [Back up and restore](#back-up-and-restore)

## Run locally

Install Docker with the Compose v2 plugin. Clone the repository and start the local stack. [Install Docker Compose](https://docs.docker.com/compose/install/)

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

Go code is in [`apps/backend`](../apps/backend). `internal/delivery` handles gRPC-Web and HTTP. `internal/usecases/catalog` coordinates imports, publication and export. `internal/repository` contains the PostgreSQL and S3 adapters. Go tests mirror the package paths under [`apps/backend/tests`](../apps/backend/tests).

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

sh scripts/catalog-compose-test.sh --fresh
docker compose -f deploy/local/docker-compose.yml down --volumes
unset COMPOSE_PROJECT_NAME WEB_PORT SITE_URL PLAYWRIGHT_MODULE
```

With Playwright installed, `PLAYWRIGHT_MODULE="$browser_tools/node_modules/playwright" make test-e2e` runs the same test and cleans up its Compose project. Set `TEST_WEB_PORT` if port 13003 is in use.

The fresh test runs SQL with the catalog inactive, simulates an unavailable S3 endpoint, then retries bootstrap. It checks import and export, a failed publication, gRPC-Web, offline routes, original XML, API rate limits and media delivery. For a manual check, visit the built site in a fresh browser profile. In DevTools, look for a POST whose URL contains `/api/catalog.v1.CatalogService/` and a response with content type `application/grpc-web+proto`. In the console, wait until `document.documentElement.dataset.offline` returns `"ready"`. Switch DevTools to Offline, then open `/element/fe` and check its photo. On a test catalog with a measurement, open `/collection`, render the chart and download its original XML. [CI workflow](../.github/workflows/ci.yml)

## Keep collection data outside Git

Keep sample records, acquisition history, wishlists, RadiaCode measurements and database dumps outside the checkout. The web API publishes catalog data for anonymous downloads and offline use. Keep private notes out of any version you publish.

```sh
umask 077
export CATALOG_DRAFT_DIR="$HOME/.local/share/periodic-table/draft"
mkdir -p "$(dirname "$CATALOG_DRAFT_DIR")"
go run ./apps/backend/cmd/periodic catalog seed "$CATALOG_DRAFT_DIR"
```

Use `catalog seed` for a new draft. It writes an editable `catalog.json` and copies the public media. To continue an existing collection, export its version into a new directory with `periodic catalog export VERSION DIRECTORY` or start from a portable backup.

```sh
go run ./apps/backend/cmd/periodic spectrum /path/to/measurement.xml example-spectrum
go run ./apps/backend/cmd/periodic collection Fe
```

The CLI validates the measurement and copies the original XML to `media/collection-spectra/`. Set `collection.Fe.spectrum.id` to `example-spectrum` and `filename` to the download name. To include a background measurement, stage its XML and set `backgroundSpectrumId` to its filename stem. The collection editor opens the chosen element as JSON in `$VISUAL` or `$EDITOR`. The browser renders the chart from the same XML served by the download link.

### Validate, import and publish

These commands use the local Compose stack. On the server, replace `docker compose -f deploy/local/docker-compose.yml` with the `pc` function below.

```sh
docker compose -f deploy/local/docker-compose.yml run -T --rm --no-deps \
  --user "$(id -u):$(id -g)" -v "$CATALOG_DRAFT_DIR:/draft:ro" \
  catalog-init catalog validate /draft

version=$(docker compose -f deploy/local/docker-compose.yml run -T --rm --no-deps \
  --user "$(id -u):$(id -g)" -v "$CATALOG_DRAFT_DIR:/draft:ro" \
  catalog-init catalog import /draft)

docker compose -f deploy/local/docker-compose.yml run -T --rm --no-deps catalog-init catalog publish "$version"
```

Import `catalog.json` and its media as one draft. A repeated import returns the same version ID. Publication checks the referenced S3 objects and updates the active version in a PostgreSQL transaction. Save the version ID with your backup. To reactivate an earlier published version, use `catalog rollback VERSION` through the same owner CLI.

## Deploy on one Linux server

Use a Linux server with Docker Engine, the Compose v2 plugin, a domain and a separate mounted disk. Follow the sample with a reverse proxy on the same host. Point the domain at the server and allow inbound TCP 80 and 443. Set the canonical URL in `apps/web/src/data/site-url.json` in your fork before building. It controls the sitemap and sharing metadata. Install the host proxy before adding the site block below. [Docker Compose in production](https://docs.docker.com/compose/how-tos/production/)

### Prepare the data disk and credentials

This example uses an existing mount at `/srv/data`. Configure the disk to mount there on boot. The following check stops the launch if the disk is absent. For an existing deployment, keep the current data paths and credentials. To move existing data to another disk, restore a database dump and a matching S3 backup on the new disk, then verify the restored stack before switching over. Pointing the PostgreSQL service at an empty directory initializes a new database.

```sh
mountpoint -q /srv/data || { echo 'Mount the data disk at /srv/data first' >&2; exit 1; }
findmnt --target /srv/data
sudo install -d -m 0750 /srv/data/periodic-table/postgres /srv/data/periodic-table/s3
sudo install -d -m 0700 -o "$(id -u)" -g "$(id -g)" /etc/periodic
```

Run the secret generator once for a new installation. Install OpenSSL first. The script expects a new target directory. The production stack mounts role-specific files for PostgreSQL and S3. Keep them outside Git and include them in your server's protected backup. [Compose secrets](https://docs.docker.com/compose/how-tos/use-secrets/)

```sh
sh deploy/prod/create-secrets.sh /etc/periodic/secrets
install -m 0600 deploy/prod/env.example /etc/periodic/compose.env
```

Edit `/etc/periodic/compose.env` to match your host.

```dotenv
CATALOG_DATA_DIR=/srv/data/periodic-table
CATALOG_SECRETS_DIR=/etc/periodic/secrets
CATALOG_IMAGE_TAG=v1.0.0
WEB_PORT=3003
```

The production file mounts the `postgres` and `s3` directories under `CATALOG_DATA_DIR` without creating missing host directories. The PostgreSQL image runs its role initialization script on an empty data directory. If the disk serves other projects, allocate a separate subdirectory for each one. PostgreSQL and S3 have no published host ports. [Production Compose file](../deploy/prod/docker-compose.yml) · [Bind mount options](https://docs.docker.com/reference/compose-file/services/#volumes) · [PostgreSQL image initialization](https://hub.docker.com/_/postgres)

### Start the first release

Check out `v1.0.0` and start with an empty PostgreSQL database. Use `CATALOG_IMAGE_TAG=v1.0.0` for the nginx, Go and migration images. You can run the build and start commands below through `make prod-config`, `make prod-build` and `make prod-up`.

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

### Roll back a catalog publication

Run `pc run -T --rm --no-deps catalog-init catalog rollback VERSION` to reactivate a published catalog version. Use a disposable database to test `migrate down`. Each SQL migration has a paired `.down.sql` file.

## Move the S3 bucket

Keep the public asset files in the [reference migration directory](../apps/backend/migrations/000002/media). The [paired SQL data migration](../apps/backend/migrations/000002_seed_public_catalog.up.sql) records their hashes, sizes and content types. `migrate up` writes the files to immutable `catalog/<sha256>` keys with conditional uploads, then reads them back to check their hashes. An interrupted run can reuse the files it already uploaded. SQL downgrade and catalog rollback leave the S3 objects available to other versions. [S3 conditional writes](https://docs.aws.amazon.com/AmazonS3/latest/userguide/conditional-writes.html) · [S3 upload checksums](https://docs.aws.amazon.com/AmazonS3/latest/userguide/checking-object-integrity-upload.html)

For SeaweedFS or a move between S3 providers, configure private rclone remotes named `catalog-old` and `catalog-new`, with access to the existing and destination buckets. Create the destination bucket with provider tools. Use its real name instead of `catalog` if it differs. Run an initial copy while serving traffic. Pause catalog imports and publications for the final pass, then repeat the copy and check.

```sh
rclone copy --metadata --immutable --dry-run catalog-old:catalog/catalog catalog-new:catalog/catalog
rclone copy --metadata --immutable catalog-old:catalog/catalog catalog-new:catalog/catalog
rclone check --download --one-way catalog-old:catalog/catalog catalog-new:catalog/catalog
```

Compare the destination with the SQL manifest. Configure the destination AWS CLI profile with the private endpoint, the bucket's region and path-style addressing if your provider requires it. Substitute your destination bucket and profile names. The loop verifies the destination metadata and SHA-256 for every key in a published catalog version. `rclone check --download` compares the wider prefix with the source.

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

Set `S3_ENDPOINT` and `S3_BUCKET` in `/etc/periodic/compose.env`. Set `AWS_REGION` and `S3_PATH_STYLE` for the provider. Update `s3-reader.aws` and `s3-writer.aws` in `CATALOG_SECRETS_DIR`. With the bundled SeaweedFS, the job already reads and writes the `catalog` bucket. For another provider, give the API read access and the owner job read and write access to `catalog/` in the destination bucket. Run `pc up -d --no-build --force-recreate --wait api catalog-init` to remount the files and apply the settings. Export the active catalog through the owner CLI and verify HTTPS in a fresh browser profile. Keep the source bucket and its credentials until validation ends. If you switch back after resuming writes, copy and verify the missing keys in the old bucket before you redirect traffic. [rclone copy](https://rclone.org/commands/rclone_copy/) · [rclone check](https://rclone.org/commands/rclone_check/) · [rclone SeaweedFS provider](https://rclone.org/s3/#seaweedfs)

For a large one-time move within Amazon S3, use S3 Batch Copy with an inventory or CSV manifest and inspect the completion report. For ongoing moves between versioned AWS buckets, set up live replication and use Batch Replication for older objects. Use AWS DataSync when its supported source and destination locations fit the move and you want managed transfer verification. [AWS Batch Copy](https://docs.aws.amazon.com/AmazonS3/latest/userguide/batch-ops-copy-object.html) · [AWS Batch Replication](https://docs.aws.amazon.com/AmazonS3/latest/userguide/s3-batch-replication-batch.html) · [AWS DataSync verification](https://docs.aws.amazon.com/datasync/latest/userguide/configure-data-verification-options.html)

## Back up and restore

Pause imports and publications while you capture a database dump and its corresponding objects. Store both on a separate backup destination. PostgreSQL's custom format supports archive inspection and restore. The portable export covers one catalog version and checks each object's SHA-256 while downloading it. Use the S3 copy procedure above to back up all keys and metadata to a separate bucket for a full database restore. [PostgreSQL pg_dump](https://www.postgresql.org/docs/17/app-pgdump.html) · [PostgreSQL pg_restore](https://www.postgresql.org/docs/17/app-pgrestore.html)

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

Create `/etc/periodic/restore.env` from the production example. Use a new data directory, separate S3 backup credentials or an empty restore bucket, and an unused `WEB_PORT`. Start PostgreSQL and S3. Into the initialized, empty target database, run `pg_restore` with `--exit-on-error --no-owner --no-privileges`. Check that the restore owner and reader match the roles in the PostgreSQL init script. Restore the matching S3 objects, run the bucket checks above, apply pending migrations and start the app. Verify the active version and run the browser smoke check before changing live traffic. If you have only the portable draft, import and publish it on a new stack to recover that version.

```sh
restore_pc() {
  docker compose -p periodic-restore --env-file /etc/periodic/restore.env \
    -f deploy/prod/docker-compose.yml "$@"
}
restore_pc up -d --wait postgres s3
restore_pc exec -T postgres pg_restore --exit-on-error --no-owner --no-privileges \
  -U catalog_owner -d catalog < "$backup_dir/catalog.pg.dump"
```
