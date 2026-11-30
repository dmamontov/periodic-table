**English** · [Русский](docs/README.ru.md) · [简体中文](docs/README.zh.md)

# Periodic Table of Elements

Explore all 118 elements, from physical properties and isotopes to crystal structures and production maps. Keep a collection of physical samples with acquisition history and RadiaCode gamma spectra. The site works offline after the first complete download and supports English, Russian and Simplified Chinese.

[Live demo](https://periodic.mamontov.tech) · [Maintainer guide](docs/catalog-deployment.md)

<table>
<tr>
<td><a href="docs/screenshots/demo-en.jpg"><img src="docs/screenshots/demo-en.jpg" width="270" alt="Periodic table"></a></td>
<td><a href="docs/screenshots/demo-en-element.jpg"><img src="docs/screenshots/demo-en-element.jpg" width="270" alt="Element card"></a></td>
<td><a href="docs/screenshots/demo-en-collection.jpg"><img src="docs/screenshots/demo-en-collection.jpg" width="270" alt="Collection sidebar"></a></td>
</tr>
</table>

## Quick start

Install Git, Docker with Compose 2.23.1+, and Make.

```sh
git clone https://github.com/dmamontov/periodic-table.git
cd periodic-table
make local-up
```

Open [http://localhost:3003](http://localhost:3003). The local stack starts nginx, the Go API, PostgreSQL and MinIO. The [SQL migration](apps/backend/migrations/000002_seed_public_catalog.up.sql) writes the public reference data to typed PostgreSQL rows. The init job verifies its media in S3 before publishing the catalog. The collection starts empty. Stop the services with `make local-down` to keep the local data volumes.

## Commands

Install Node.js, pnpm and Go to run the build and local checks. See the [prerequisites](docs/catalog-deployment.md#run-locally) for versions.

| Command | Purpose |
|---|---|
| `make local-ps` | Show the local services and init job status |
| `make local-logs` | Follow the local service logs |
| `make check` | Run type checks, lint, frontend coverage, Go race tests and vet |
| `make lint-go` | Run the Go linter used in CI |
| `make lint-sql` | Check PostgreSQL migrations with Squawk |
| `make test-catalog-compose` | Test the catalog, PostgreSQL, MinIO and nginx in Compose |
| `make test-e2e` | Test gRPC-Web and offline use in Chromium |
| `make build` | Build the frontend and compile the Go CLI |

## Documentation

- [Maintainer guide](docs/catalog-deployment.md) ([Русский](docs/catalog-deployment.ru.md), [简体中文](docs/catalog-deployment.zh.md)). Run and test the site, edit collection and wishlist entries, deploy to your server, move S3 objects, or restore backups.
- [Local Compose](deploy/local/docker-compose.yml) and [production Compose](deploy/prod/docker-compose.yml). The server configuration uses file-mounted secrets and paths on your data disk.
- [Vue and nginx](apps/web), [Go backend, CLI and migrations](apps/backend), and [gRPC-Web contract](proto).

## Contributing

Open an [issue](https://github.com/dmamontov/periodic-table/issues) for a bug or a reference data correction. Include the element, a source when applicable, and steps to reproduce. Run `make check` before opening a pull request. Keep measurements, credentials and database backups outside Git.

## Data and license

Reference properties, safety labels, photos and production data come from public sources including PubChem, Wikipedia and the USGS Mineral Commodity Summaries. The production map uses [@svg-maps/world](https://github.com/VictorCazanave/svg-maps) (CC BY 4.0). The live demo's gamma spectra are the owner's measurements.

The project code uses the [MIT License](LICENSE). Reference data and images may have their own terms.
