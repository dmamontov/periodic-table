# Back up and restore

[Documentation](../README.md)

**English** · [Русский](../ru/backups.md) · [简体中文](../zh/backups.md)

## Create a backup

Pause edits and keep a PostgreSQL dump together with a copy of the S3 objects and their metadata. Store both on a separate backup destination. Load the [`pc` helper](deployment.md#production-compose) for the live stack. [Copy S3 objects](storage.md)

```sh
umask 077
backup_dir=$(mktemp -d "$HOME/.periodic-backup.XXXXXX")
active=$(pc exec -T postgres psql -U catalog_owner -d catalog -Atc 'SELECT version_id FROM active_catalog')
printf '%s\n' "$active" > "$backup_dir/active-version"
pc exec -T postgres pg_dump -U catalog_owner -Fc catalog > "$backup_dir/catalog.pg.dump"
pc exec -T postgres pg_restore --list < "$backup_dir/catalog.pg.dump"
```

## Restore to a separate stack

Create `/etc/periodic/restore.env` from the [production example](../../deploy/prod/env.example). Set fresh PostgreSQL and MinIO data directories and a free `WEB_PORT`. [Prepare the data directories](deployment.md)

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

Copy the matching S3 objects into the restore bucket before starting the app. Use `restore_pc` when querying the manifest. [Verify the S3 bucket](storage.md#verify-the-destination)

```sh
restore_pc up -d --build --wait
restored=$(restore_pc exec -T postgres psql -U catalog_owner -d catalog -Atqc 'SELECT version_id FROM active_catalog')
test "$restored" = "$(cat "$backup_dir/active-version")"
```

Check the site before switching traffic. [Browser verification](testing.md#verify-in-a-browser)
