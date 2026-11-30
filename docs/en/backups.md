# Back up and restore

[Documentation](../README.md)

**English** · [Русский](../ru/backups.md) · [简体中文](../zh/backups.md)

## Create a backup

Pause collection and wishlist edits while you capture a database dump and its S3 objects. Store both on a separate backup destination. Use `pc` for the live stack and copy all keys with their metadata. [Production Compose commands](deployment.md#production-compose) · [Copy S3 objects](storage.md)

PostgreSQL's custom format supports archive inspection and restore. [PostgreSQL pg_dump](https://www.postgresql.org/docs/17/app-pgdump.html) · [PostgreSQL pg_restore](https://www.postgresql.org/docs/17/app-pgrestore.html)

```sh
umask 077
backup_dir=$(mktemp -d "$HOME/.periodic-backup.XXXXXX")
active=$(pc exec -T postgres psql -U catalog_owner -d catalog -Atc 'SELECT version_id FROM active_catalog')
printf '%s\n' "$active" > "$backup_dir/active-version"
pc exec -T postgres pg_dump -U catalog_owner -Fc catalog > "$backup_dir/catalog.pg.dump"
pc exec -T postgres pg_restore --list < "$backup_dir/catalog.pg.dump"
```

## Restore to a separate stack

Create `/etc/periodic/restore.env` from the production example. Prepare fresh PostgreSQL and MinIO data directories and use an unused `WEB_PORT`. The target PostgreSQL init script creates the roles used by the application. Start PostgreSQL and MinIO, initialize the target bucket, and restore the dump into the empty database. [Production configuration example](../../deploy/prod/env.example) · [Prepare the data directories](deployment.md)

```sh
restore_pc() {
  docker compose -p periodic-restore --env-file /etc/periodic/restore.env \
    -f deploy/prod/docker-compose.yml "$@"
}
restore_pc up -d --wait postgres s3
restore_pc run -T --rm --no-deps s3-init
restore_pc exec -T postgres pg_restore --exit-on-error --no-owner --no-privileges \
  -U catalog_owner -d catalog < "$backup_dir/catalog.pg.dump"
```

Copy the matching S3 objects into the restore bucket. Use `restore_pc` instead of `pc` when querying the restored database to verify those objects. [Verify the S3 bucket](storage.md#verify-the-destination)

Start the restored application. Compose applies pending migrations. Check that the restored active version matches the backup, then verify the site before switching traffic. [Browser verification](testing.md#verify-in-a-browser)

```sh
restore_pc up -d --build --wait
restored=$(restore_pc exec -T postgres psql -U catalog_owner -d catalog -Atqc 'SELECT version_id FROM active_catalog')
test "$restored" = "$(cat "$backup_dir/active-version")"
```
