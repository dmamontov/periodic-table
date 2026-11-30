# Резервное копирование и восстановление

[Документация](README.md#документация)

[English](../en/backups.md) · **Русский** · [简体中文](../zh/backups.md)

## Создание резервной копии

Приостановите редактирование коллекции и вишлиста, пока сохраняете дамп и соответствующие объекты. Храните их на отдельном носителе. Используйте `pc` для рабочего стека и скопируйте все ключи S3 с метаданными. [Команды для серверного Compose](deployment.md#production-compose) · [Копирование объектов S3](storage.md)

Формат custom позволяет проверить состав архива и восстановить базу через `pg_restore`. [PostgreSQL pg_dump](https://www.postgresql.org/docs/17/app-pgdump.html) · [PostgreSQL pg_restore](https://www.postgresql.org/docs/17/app-pgrestore.html)

```sh
umask 077
backup_dir=$(mktemp -d "$HOME/.periodic-backup.XXXXXX")
active=$(pc exec -T postgres psql -U catalog_owner -d catalog -Atc 'SELECT version_id FROM active_catalog')
printf '%s\n' "$active" > "$backup_dir/active-version"
pc exec -T postgres pg_dump -U catalog_owner -Fc catalog > "$backup_dir/catalog.pg.dump"
pc exec -T postgres pg_restore --list < "$backup_dir/catalog.pg.dump"
```

## Восстановление в отдельном стеке

Создайте `/etc/periodic/restore.env` по образцу серверной конфигурации. Подготовьте новые каталоги PostgreSQL и MinIO и задайте свободный `WEB_PORT`. Скрипт инициализации PostgreSQL создаст роли приложения. Запустите PostgreSQL и MinIO, создайте целевой бакет и восстановите дамп в пустую базу. [Пример серверной конфигурации](../../deploy/prod/env.example) · [Подготовка каталогов](deployment.md)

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

Скопируйте соответствующие объекты S3 в бакет восстановления. При проверке подставьте `restore_pc` вместо `pc`, чтобы взять манифест из восстановленной базы. [Проверка бакета S3](storage.md#verify-the-destination)

Запустите восстановленный стек. Compose применит ожидающие миграции. Сверьте активную версию с резервной копией, затем проверьте сайт перед переключением трафика. [Проверка в браузере](testing.md#verify-in-a-browser)

```sh
restore_pc up -d --build --wait
restored=$(restore_pc exec -T postgres psql -U catalog_owner -d catalog -Atqc 'SELECT version_id FROM active_catalog')
test "$restored" = "$(cat "$backup_dir/active-version")"
```
