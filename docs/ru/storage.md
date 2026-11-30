# Перенос бакета S3

[Документация](README.md#документация)

[English](../en/storage.md) · **Русский** · [简体中文](../zh/storage.md)

Публичные файлы лежат в [каталоге миграции справочника](../../apps/backend/migrations/000002/media). [SQL-миграция данных](../../apps/backend/migrations/000002_seed_public_catalog.up.sql) записывает их хеши, размеры и типы. Команда `migrate up` создаёт ключи `catalog/<sha256>` условной записью, затем считывает объекты и сверяет хеши. После прерывания повторный запуск использует уже загруженные файлы. Откат схемы или версии каталога оставляет объекты в S3, поскольку на них могут ссылаться другие версии. [Условная запись S3](https://docs.aws.amazon.com/AmazonS3/latest/userguide/conditional-writes.html) · [Контрольные суммы S3](https://docs.aws.amazon.com/AmazonS3/latest/userguide/checking-object-integrity-upload.html)

Анимации кристаллических решёток входят в сборку фронтенда. Workbox сохраняет их для просмотра офлайн.

## Копирование объектов

Настройте два приватных подключения rclone к экземплярам MinIO с именами `catalog-old` и `catalog-new`. На целевом стеке запустите `s3-init` для создания бакета. Подставьте его имя в команды ниже. Первую копию можно сделать при работающем сайте. Перед последним проходом и проверкой приостановите редактирование коллекции и вишлиста.

```sh
rclone copy --metadata --immutable --dry-run catalog-old:catalog/catalog catalog-new:catalog/catalog
rclone copy --metadata --immutable catalog-old:catalog/catalog catalog-new:catalog/catalog
rclone check --download --one-way catalog-old:catalog/catalog catalog-new:catalog/catalog
```

<a name="verify-the-destination"></a>

## Проверка нового бакета

Определите функцию `pc` для исходного стека и сверьте данные назначения с SQL-манифестом. В профиле AWS CLI укажите приватный endpoint, регион и path-style, если его требует провайдер. Подставьте свой целевой бакет и профиль. `rclone check --download` сверяет байты с источником. Цикл проверяет метаданные и SHA-256 каждого ключа в опубликованных версиях каталога. [Команды для серверного Compose](deployment.md#production-compose)

```sh
(
  set -eu
  verify_dir=$(mktemp -d)
  trap 'rm -r "$verify_dir"' EXIT
  manifest="$verify_dir/manifest"
  pc exec -T postgres psql -U catalog_owner -d catalog -At -F '|' -c \
    "SELECT DISTINCT m.sha256, m.bytes, m.content_type
       FROM media_objects m JOIN catalog_media cm ON cm.sha256 = m.sha256
       JOIN catalog_versions v ON v.id = cm.version_id
       WHERE v.published_at IS NOT NULL" > "$manifest"
  while IFS='|' read -r hash size mime; do
    actual=$(aws --profile catalog-new s3api get-object \
      --bucket catalog --key "catalog/$hash" \
      --query '[ContentLength, ContentType, Metadata.sha256]' --output text \
      "$verify_dir/object")
    expected=$(printf '%s\t%s\t%s' "$size" "$mime" "$hash")
    test "$actual" = "$expected" || { echo "Metadata mismatch: $hash" >&2; exit 1; }
    printf '%s  %s\n' "$hash" "$verify_dir/object" | sha256sum --check --status
  done < "$manifest"
)
```

Запустите отдельный Compose-проект со своим `CATALOG_DATA_DIR` и портом. Перед переключением трафика проверьте активную версию каталога и HTTPS в новом профиле браузера. Сохраните исходный бакет и доступ к нему до конца проверки. [Копирование rclone](https://rclone.org/commands/rclone_copy/) · [Проверка rclone](https://rclone.org/commands/rclone_check/)
