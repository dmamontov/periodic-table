# Run locally

[Documentation](../README.md)

**English** · [Русский](../ru/development.md) · [简体中文](../zh/development.md)

## Start the site

Install Git, Make and Docker with Compose 2.23.1+.

```sh
git clone https://github.com/dmamontov/periodic-table.git
cd periodic-table
make local-up
```

Open [localhost:3003](http://localhost:3003). A fresh stack loads the public catalog and an empty collection. Use `WEB_PORT=3303 make local-up` if port 3003 is occupied.

- `make local-ps` shows container status. Expect `catalog-init` to exit with code 0.
- `make local-logs` shows logs. `make local-down` stops the stack and keeps the volumes.

## Edit the frontend

Install Node.js 22.18+, pnpm 10.17.1 and Go 1.24.2+. Keep Compose running and start Vite in another terminal.

```sh
pnpm install --frozen-lockfile
CATALOG_API_URL=http://localhost:3003 pnpm dev
```

Use [localhost:5173](http://localhost:5173) for hot reload and the Compose site for offline checks. If you changed `WEB_PORT`, use that port in `CATALOG_API_URL`.
