# Run the tests

[Documentation](../README.md)

**English** · [Русский](../ru/testing.md) · [简体中文](../zh/testing.md)

## Local checks

Install the [development tools](development.md#edit-the-frontend), then run these commands from the repository root.

```sh
pnpm install --frozen-lockfile
make check
```

Use `make test` for unit tests only and `make build` for the production build.

## Integration and browser tests

Start Docker, then run:

```sh
make test-catalog-compose
pnpm --dir apps/web exec playwright install chromium
make test-e2e
```

- **Go Compose** checks migrations, MinIO and the owner CLI. It uses port 13004. [Go test](../../apps/backend/tests/integration/compose_test.go)
- **Playwright** checks catalog loading and offline use. It uses port 13003. Add `--with-deps` to the browser install on Linux if you need system libraries. [Browser test](../../apps/web/tests/e2e/catalog.spec.ts)

Both suites create temporary stacks with synthetic data. Override the port with `TEST_WEB_PORT`. Browser failures leave logs and traces in `apps/web/test-results/`.

Use `make lint-go` and `make lint-sql` for the extra linters. After changing the protobuf contract, install Buf and the [configured generators](../../proto/buf.gen.yaml), then run `(cd proto && buf lint && buf generate)`.

<a name="verify-in-a-browser"></a>

## Check a running site

1. Open the site in a fresh browser profile. In DevTools, confirm that `/api/catalog/version` and `/api/catalog/snapshot` return HTTP 200 and `document.documentElement.dataset.offline` reaches `"ready"`.
2. Switch **Network** to **Offline** and open `/element/fe` in the same tab. Check that its photo loads. If the collection has a spectrum, check its chart and XML download.
