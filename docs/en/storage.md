# Move the S3 bucket

[Documentation](../README.md)

**English** · [Русский](../ru/storage.md) · [简体中文](../zh/storage.md)

Configure private rclone remotes named `catalog-old` and `catalog-new`. Run `s3-init` on the destination stack to create the bucket. Replace the first `catalog` after each colon if your bucket has a different name.

You can copy while the site serves traffic. Pause collection and wishlist edits before the final copy and check.

```sh
rclone copy --metadata --immutable --dry-run catalog-old:catalog/catalog catalog-new:catalog/catalog
rclone copy --metadata --immutable catalog-old:catalog/catalog catalog-new:catalog/catalog
rclone check --download --one-way catalog-old:catalog/catalog catalog-new:catalog/catalog
```

Point a test stack at the destination and check the active version and site before switching traffic. Keep the source bucket until the check passes. [Browser verification](testing.md#verify-in-a-browser)

<a name="verify-the-destination"></a>

<details>
<summary>Verify checksums and metadata against PostgreSQL</summary>

Load the [`pc` helper](deployment.md#production-compose) for the database you want to check. Configure the AWS CLI profile `catalog-new` for the destination MinIO endpoint, region and path-style addressing. Update the bucket name in the command if needed.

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
