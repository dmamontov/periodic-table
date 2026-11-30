# Periodic Table documentation

[Project README](../README.md) · [Русский](ru/README.md#документация) · [简体中文](zh/README.md#文档)

nginx serves the Vue build and proxies catalog requests to the Go API. PostgreSQL holds catalog versions. MinIO stores photos and spectra. Crystal lattice animations ship with the frontend.

| Task | Guide |
| --- | --- |
| Start the Compose stack and work on the frontend with Vite. | [Run locally](en/development.md) |
| Run unit tests, Go integration tests, and Playwright browser checks. | [Run the tests](en/testing.md) |
| Edit samples and wishlist entries. Attach original RadiaCode XML files. | [Edit the collection and wishlist](en/collection.md) |
| Prepare the data disk, configure credentials, and put the site behind HTTPS. | [Deploy on one Linux server](en/deployment.md) |
| Copy the MinIO bucket and verify the destination against PostgreSQL. | [Move the S3 bucket](en/storage.md) |
| Capture matching PostgreSQL and S3 backups and restore them on a separate stack. | [Back up and restore](en/backups.md) |

## Repository files

- [Local Compose](../deploy/local/docker-compose.yml) and [production Compose](../deploy/prod/docker-compose.yml)
- [Go backend](../apps/backend), [SQL migrations](../apps/backend/migrations), and [Vue frontend](../apps/web)
- [gRPC-Web contract](../proto) and [CI workflow](../.github/workflows/ci.yml)
