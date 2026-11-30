# 迁移 S3 存储桶

[文档](README.md#文档)

[English](../en/storage.md) · [Русский](../ru/storage.md) · **简体中文**

配置名为 `catalog-old` 和 `catalog-new` 的私有 rclone remote。在目标环境运行 `s3-init`，创建存储桶。如果桶名不同，替换每个冒号后面的第一个 `catalog`。

站点运行时可以执行首次复制。最后一次复制和检查之前，暂停编辑收藏和愿望清单。

```sh
rclone copy --metadata --immutable --dry-run catalog-old:catalog/catalog catalog-new:catalog/catalog
rclone copy --metadata --immutable catalog-old:catalog/catalog catalog-new:catalog/catalog
rclone check --download --one-way catalog-old:catalog/catalog catalog-new:catalog/catalog
```

在测试环境中连接新存储桶。切换流量前核对活动目录版本并检查网站。检查通过前保留源存储桶。[浏览器检查](testing.md#verify-in-a-browser)

<a name="verify-the-destination"></a>

<details>
<summary>对照 PostgreSQL 校验哈希与元数据</summary>

为要检查的数据库定义 [`pc` 函数](deployment.md#production-compose)。在 AWS CLI 的 `catalog-new` 配置中设置目标 MinIO 端点、区域和 path-style 寻址。按需替换命令中的桶名。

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
