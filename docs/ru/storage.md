# Перенос бакета S3

[Документация](README.md#документация)

[English](../en/storage.md) · **Русский** · [简体中文](../zh/storage.md)

Настройте приватные подключения rclone `catalog-old` и `catalog-new`. Запустите `s3-init` на целевом стеке, чтобы создать бакет. Если бакет называется иначе, замените первый `catalog` после двоеточия.

Первую копию можно сделать при работающем сайте. Перед заключительным копированием и проверкой приостановите правки коллекции и вишлиста.

```sh
rclone copy --metadata --immutable --dry-run catalog-old:catalog/catalog catalog-new:catalog/catalog
rclone copy --metadata --immutable catalog-old:catalog/catalog catalog-new:catalog/catalog
rclone check --download --one-way catalog-old:catalog/catalog catalog-new:catalog/catalog
```

Подключите новый бакет к тестовому стеку. Перед переключением трафика проверьте активную версию и сайт. Сохраните доступ к исходному бакету до конца проверки. [Проверка в браузере](testing.md#verify-in-a-browser)

<a name="verify-the-destination"></a>

<details>
<summary>Сверить контрольные суммы и метаданные с PostgreSQL</summary>

Определите [функцию `pc`](deployment.md#production-compose) для нужной базы. Настройте профиль AWS CLI `catalog-new` с адресом и регионом целевого MinIO и path-style. Если имя бакета отличается, замените его в команде.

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

</details>
