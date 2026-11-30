# 备份和恢复

[文档](README.md#文档)

[English](../en/backups.md) · [Русский](../ru/backups.md) · **简体中文**

## 创建备份

暂停编辑，将 PostgreSQL 转储、S3 对象及其元数据保存在独立的备份位置。为生产环境定义 [`pc` 函数](deployment.md#production-compose)。[复制 S3 对象](storage.md)

```sh
umask 077
backup_dir=$(mktemp -d "$HOME/.periodic-backup.XXXXXX")
active=$(pc exec -T postgres psql -U catalog_owner -d catalog -Atc 'SELECT version_id FROM active_catalog')
printf '%s\n' "$active" > "$backup_dir/active-version"
pc exec -T postgres pg_dump -U catalog_owner -Fc catalog > "$backup_dir/catalog.pg.dump"
pc exec -T postgres pg_restore --list < "$backup_dir/catalog.pg.dump"
```

## 恢复到独立环境

参照[生产配置示例](../../deploy/prod/env.example)创建 `/etc/periodic/restore.env`。使用独立的 PostgreSQL 与 MinIO 数据目录和未占用的 `WEB_PORT`。[准备数据目录](deployment.md)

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

启动应用前，将对应的 S3 对象复制到恢复桶。用 `restore_pc` 从恢复后的数据库读取清单。[验证存储桶](storage.md#verify-the-destination)

```sh
restore_pc up -d --build --wait
restored=$(restore_pc exec -T postgres psql -U catalog_owner -d catalog -Atqc 'SELECT version_id FROM active_catalog')
test "$restored" = "$(cat "$backup_dir/active-version")"
```

切换流量前检查网站。[浏览器检查](testing.md#verify-in-a-browser)
