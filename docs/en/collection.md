# Edit the collection and wishlist

[Documentation](../README.md)

**English** · [Русский](../ru/collection.md) · [简体中文](../zh/collection.md)

Keep measurements, credentials and backup files outside the checkout. The public API includes saved collection entries and wishlist candidates for offline use.

Start the local stack, then run the owner CLI in an interactive terminal.

```sh
docker compose -f deploy/local/docker-compose.yml run --rm --no-deps catalog-init collection Fe
docker compose -f deploy/local/docker-compose.yml run --rm --no-deps catalog-init wishlist Fe
```

Omit the symbol to select an element in the form. For screen-reader prompts, add `--accessible`. The collection form loads the current sample. The wishlist form lets you add a candidate or select one to edit. Review the confirmation before saving. Each save activates a new catalog version in PostgreSQL, which the browser can download for offline use. On the server, replace the local Compose command with `pc`. [Production Compose commands](deployment.md#production-compose)

To attach a measurement, mount the original XML read-only and enter its container path in the spectrum field.

```sh
docker compose -f deploy/local/docker-compose.yml run --rm --no-deps \
  -v "/absolute/path/measurement.xml:/input/measurement.xml:ro" \
  catalog-init collection U
```

The CLI checks the XML and its checksum in MinIO before saving the new catalog version. Leave the spectrum field blank to keep the existing measurement. The database stores its reference and the browser renders the chart from the original XML.
