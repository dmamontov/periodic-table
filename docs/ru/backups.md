# Резервное копирование и восстановление

[Документация](README.md#документация)

[English](../en/backups.md) · **Русский** · [简体中文](../zh/backups.md)

## Создание резервной копии

Приостановите правки коллекции и вишлиста. Сохраните дамп PostgreSQL и копию объектов S3 с метаданными на отдельном носителе. Определите [функцию `pc`](deployment.md#production-compose) для рабочего стека. [Копирование объектов S3](storage.md)

```sh
umask 077
backup_dir=$(mktemp -d "$HOME/.periodic-backup.XXXXXX")
active=$(pc exec -T postgres psql -U catalog_owner -d catalog -Atc 'SELECT version_id FROM active_catalog')
printf '%s\n' "$active" > "$backup_dir/active-version"
pc exec -T postgres pg_dump -U catalog_owner -Fc catalog > "$backup_dir/catalog.pg.dump"
pc exec -T postgres pg_restore --list < "$backup_dir/catalog.pg.dump"
```

## Восстановление в отдельном стеке

Создайте `/etc/periodic/restore.env` по [серверному примеру](../../deploy/prod/env.example). Укажите отдельные каталоги PostgreSQL и MinIO и свободный `WEB_PORT`. [Подготовка каталогов](deployment.md)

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

Перед запуском приложения скопируйте соответствующие объекты S3 в бакет восстановления. Для чтения манифеста из восстановленной базы используйте `restore_pc`. [Проверка бакета](storage.md#verify-the-destination)

```sh
restore_pc up -d --build --wait
restored=$(restore_pc exec -T postgres psql -U catalog_owner -d catalog -Atqc 'SELECT version_id FROM active_catalog')
test "$restored" = "$(cat "$backup_dir/active-version")"
```

Проверьте сайт перед переключением трафика. [Проверка в браузере](testing.md#verify-in-a-browser)
