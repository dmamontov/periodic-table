# 迁移 S3 存储桶

[文档](README.md#文档)

[English](../en/storage.md) · [Русский](../ru/storage.md) · **简体中文**

公开媒体文件位于[参考数据迁移目录](../../apps/backend/migrations/000002/media)。[SQL 数据迁移](../../apps/backend/migrations/000002_seed_public_catalog.up.sql)记录文件的哈希值、大小和类型。`migrate up` 使用条件写入创建 `catalog/<sha256>` 键，然后回读文件验证哈希值。中断后重试时，已上传的文件可以复用。回滚 SQL 或切换目录版本后，S3 会保留这些对象供其他版本使用。[S3 条件写入](https://docs.aws.amazon.com/AmazonS3/latest/userguide/conditional-writes.html) · [S3 上传校验](https://docs.aws.amazon.com/AmazonS3/latest/userguide/checking-object-integrity-upload.html)

晶格动画随前端构建发布，由 Workbox 预缓存以支持离线查看。

## 复制对象

为两个 MinIO 实例配置名为 `catalog-old` 和 `catalog-new` 的私有 rclone remote。在目标环境运行 `s3-init` 创建存储桶。在下列命令中使用配置的存储桶名称。首次复制可以在站点运行时执行。最后一次复制和验证前，请暂停编辑收藏和愿望清单。

```sh
rclone copy --metadata --immutable --dry-run catalog-old:catalog/catalog catalog-new:catalog/catalog
rclone copy --metadata --immutable catalog-old:catalog/catalog catalog-new:catalog/catalog
rclone check --download --one-way catalog-old:catalog/catalog catalog-new:catalog/catalog
```

<a name="verify-the-destination"></a>

## 验证目标存储桶

为源环境定义 `pc` 函数，然后用 SQL 清单核对目标端数据。在 AWS CLI 配置中为目标设定私有端点和区域，提供商要求时启用 path-style 寻址。替换示例中的桶名和配置名称。`rclone check --download` 会比较两端的内容，下列循环会校验已发布目录版本中每个键的元数据和 SHA-256。[生产 Compose 命令](deployment.md#production-compose)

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

使用独立的 `CATALOG_DATA_DIR` 和端口启动另一个 Compose 项目。切换流量前，核对活动目录的版本，并在新的浏览器配置中验证 HTTPS。验证结束前，请保留源存储桶及其访问权限。[rclone copy](https://rclone.org/commands/rclone_copy/) · [rclone check](https://rclone.org/commands/rclone_check/)
