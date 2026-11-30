# Edit the collection and wishlist

[Documentation](../README.md)

**English** · [Русский](../ru/collection.md) · [简体中文](../zh/collection.md)

Start the [local stack](development.md) and run either command in an interactive terminal.

```sh
docker compose -f deploy/local/docker-compose.yml run --rm --no-deps catalog-init collection Fe
docker compose -f deploy/local/docker-compose.yml run --rm --no-deps catalog-init wishlist Fe
```

Leave out `Fe` to choose an element in the form. Use `--accessible` for text prompts. On the server, use `pc` in place of the local Compose prefix. [Server commands](deployment.md#production-compose)

## Attach a spectrum

```sh
docker compose -f deploy/local/docker-compose.yml run --rm --no-deps \
  -v "/absolute/path/measurement.xml:/input/measurement.xml:ro" \
  catalog-init collection U
```

Enter `/input/measurement.xml` in the form. Leave the field blank to keep an existing spectrum. Saved entries and spectra are available through the public API. Keep original measurements and backups outside Git.
