# Run locally

[Documentation](../README.md)

**English** · [Русский](../ru/development.md) · [简体中文](../zh/development.md)

Install Docker with the Compose 2.23.1+ plugin. Clone the repository and start the local stack. [Install Docker Compose](https://docs.docker.com/compose/install/)

```sh
git clone https://github.com/dmamontov/periodic-table.git
cd periodic-table
docker compose -f deploy/local/docker-compose.yml up -d --build --wait
docker compose -f deploy/local/docker-compose.yml ps -a
curl --fail --silent --output /dev/null http://localhost:3003/
```

Open [localhost:3003](http://localhost:3003). In a fresh database the [reference data migration](../../apps/backend/migrations/000002_seed_public_catalog.up.sql) writes 118 elements, 354 translations, isotopes, producing countries and the public media manifest. PostgreSQL stores typed rows. Go assembles the v1 protobuf response in memory when serving gRPC-Web. The `catalog-init` job uploads the public media, verifies their hashes in S3, then activates the reference version. An empty collection is normal on this stack. `catalog-init` should exit with code 0. On an existing stack the active version stays in use.

```sh
docker compose -f deploy/local/docker-compose.yml logs --tail=100 catalog-init api
docker compose -f deploy/local/docker-compose.yml exec -T postgres psql -U catalog_owner -d catalog -Atc \
  'SELECT a.version_id, (SELECT count(*) FROM elements WHERE version_id = a.version_id) FROM active_catalog a'
docker compose -f deploy/local/docker-compose.yml exec -T api wget -q -O /dev/null http://127.0.0.1:8080/readyz
```

`docker compose -f deploy/local/docker-compose.yml down` stops the stack and keeps its volumes. Pick a different port with `WEB_PORT=3303` if port 3003 is in use. The corresponding Make targets are `make local-up`, `make local-ps`, `make local-logs` and `make local-down`.

## Work on the frontend

Install Node.js 22.18 or later, pnpm 10.17.1 and Go 1.24.2 or later. Leave the Compose stack running and start Vite in another terminal.

```sh
pnpm install --frozen-lockfile
CATALOG_API_URL=http://localhost:3003 pnpm dev
```

Open [localhost:5173](http://localhost:5173) for hot reload. Use the nginx build on port 3003 to test the service worker and offline caching. The web container runs nginx. Node and Go run during the image build.

Go code is in [`apps/backend`](../../apps/backend). `internal/delivery` handles gRPC-Web and HTTP. `internal/usecases/catalog` coordinates public bootstrap and owner edits. `internal/repository` contains the PostgreSQL and S3 adapters. Go tests mirror the package paths under [`apps/backend/tests`](../../apps/backend/tests).
