# Move the S3 bucket

[Documentation](../README.md)

**English** · [Русский](../ru/storage.md) · [简体中文](../zh/storage.md)

Keep the public asset files in the [reference migration directory](../../apps/backend/migrations/000002/media). The [paired SQL data migration](../../apps/backend/migrations/000002_seed_public_catalog.up.sql) records their hashes, sizes and content types. `migrate up` writes the files to immutable `catalog/<sha256>` keys with conditional uploads, then reads them back to check their hashes. An interrupted run can reuse the files it already uploaded. SQL downgrades leave the S3 objects available to other versions. [S3 conditional writes](https://docs.aws.amazon.com/AmazonS3/latest/userguide/conditional-writes.html) · [S3 upload checksums](https://docs.aws.amazon.com/AmazonS3/latest/userguide/checking-object-integrity-upload.html)

Crystal-grid animations ship with the frontend and Workbox precaches them for offline browsing.

## Copy the objects

Configure private rclone remotes named `catalog-old` and `catalog-new` for the two MinIO instances. Run `s3-init` on the destination stack to create the bucket. Use the configured bucket name in the commands below. You can make the first copy while serving traffic. Pause collection and wishlist edits for the final copy and verification.

```sh
rclone copy --metadata --immutable --dry-run catalog-old:catalog/catalog catalog-new:catalog/catalog
rclone copy --metadata --immutable catalog-old:catalog/catalog catalog-new:catalog/catalog
rclone check --download --one-way catalog-old:catalog/catalog catalog-new:catalog/catalog
```

<a name="verify-the-destination"></a>

## Verify the destination

Load the `pc` function for the source stack, then compare the destination with the SQL manifest. Configure the destination AWS CLI profile with the private endpoint, the bucket's region and path-style addressing. Substitute your destination bucket and profile names. The loop verifies metadata and SHA-256 for every key in a published catalog version. `rclone check --download` compares the wider prefix with the source. [Production Compose commands](deployment.md#production-compose)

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

Start a separate Compose project with its own `CATALOG_DATA_DIR` and port to verify the destination before switching traffic. Check the active catalog version and verify HTTPS in a fresh browser profile. Keep the source bucket and access to it through validation. [rclone copy](https://rclone.org/commands/rclone_copy/) · [rclone check](https://rclone.org/commands/rclone_check/)
