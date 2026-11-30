# Run the tests

[Documentation](../README.md)

**English** · [Русский](../ru/testing.md) · [简体中文](../zh/testing.md)

## Run the code checks

Run the following from the repository root. Frontend CI runs type checking, lint and the Vitest coverage thresholds. Go CI runs tests with the race detector and `go vet`. CI also checks Go code with golangci-lint 2.13.0 and PostgreSQL migrations with Squawk 2.68.0. Put both binaries on your PATH to reproduce the checks locally. [golangci-lint](https://golangci-lint.run/docs/welcome/install/local/) · [Squawk](https://squawkhq.com/docs/)

```sh
pnpm check
pnpm build
(cd apps/backend && go test -race -coverpkg=./internal/...,./migrations ./tests/... && go vet ./...)
make lint-go
make lint-sql
```

## Regenerate the gRPC-Web clients

When you change the protobuf contract, install Buf and the three generators listed in [buf.gen.yaml](../../proto/buf.gen.yaml), then regenerate both Go and TypeScript clients.

```sh
(cd proto && buf lint && buf generate)
```

## Test the catalog in Docker Compose

```sh
make test-catalog-compose
```

`TestCatalogCompose` checks SQL upgrades and downgrades, activation after a failed S3 upload, collection and wishlist edits, and gRPC-Web routes and rate limits through nginx. It uses port 13004. Run it through Make to enable the `catalog_integration` build tag. [Go test entry point](../../apps/backend/tests/integration/compose_test.go)

## Test the browser and offline mode

```sh
pnpm install --frozen-lockfile
pnpm --dir apps/web exec playwright install chromium
make test-e2e
```

The Playwright suite downloads the catalog in Chromium, disables the network, and checks direct navigation, images, the spectrum chart, and the original XML download. It uses port 13003. CI installs Chromium with `--with-deps` and uploads the trace and Compose logs on failure. To view a local trace, run `pnpm --dir apps/web exec playwright show-trace test-results/TEST_DIRECTORY/trace.zip`. [Playwright scenario](../../apps/web/tests/e2e/catalog.spec.ts) · [CI workflow](../../.github/workflows/ci.yml)

Each suite creates and removes its own Compose project and volumes. Both use the same synthetic sample and spectrum. Set `TEST_WEB_PORT` when the default port is occupied.

<a name="verify-in-a-browser"></a>

## Verify a running site in a browser

1. Open the site in a fresh browser profile. In **Network**, find the POST requests to `/api/catalog/version` and `/api/catalog/snapshot`. Check for HTTP 200 and the content type `application/grpc-web+proto`.
2. In **Console**, wait until `document.documentElement.dataset.offline` returns `"ready"`.
3. Switch **Network** to **Offline**. Keep DevTools open, enter `/element/fe` in the same tab and check that the photo loads. If the collection contains a spectrum, open its element, check the chart and download the XML.
