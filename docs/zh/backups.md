# 备份和恢复

[文档](README.md#文档)

[English](../en/backups.md) · [Русский](../ru/backups.md) · **简体中文**

## 创建备份

暂停编辑收藏和愿望清单。使用生产环境的 `pc` 函数保存数据库转储。将转储以及所有 S3 对象和元数据存放在独立的备份位置。[生产 Compose 命令](deployment.md#production-compose) · [复制 S3 对象](storage.md)

PostgreSQL 的 custom 格式支持查看归档内容并通过 `pg_restore` 恢复。[PostgreSQL pg_dump](https://www.postgresql.org/docs/17/app-pgdump.html) · [PostgreSQL pg_restore](https://www.postgresql.org/docs/17/app-pgrestore.html)

```sh
umask 077
backup_dir=$(mktemp -d "$HOME/.periodic-backup.XXXXXX")
active=$(pc exec -T postgres psql -U catalog_owner -d catalog -Atc 'SELECT version_id FROM active_catalog')
printf '%s\n' "$active" > "$backup_dir/active-version"
pc exec -T postgres pg_dump -U catalog_owner -Fc catalog > "$backup_dir/catalog.pg.dump"
pc exec -T postgres pg_restore --list < "$backup_dir/catalog.pg.dump"
```

## 恢复到独立环境

参照生产配置创建 `/etc/periodic/restore.env`。准备新的 PostgreSQL 和 MinIO 数据目录，并使用未占用的 `WEB_PORT`。PostgreSQL 初始化脚本会创建应用角色。启动 PostgreSQL 和 MinIO，创建目标存储桶，再将转储恢复到空数据库。[生产配置示例](../../deploy/prod/env.example) · [准备数据目录](deployment.md)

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

将对应的 S3 对象复制到恢复用的存储桶。验证时用 `restore_pc` 代替 `pc`，从恢复后的数据库读取清单。[验证 S3 存储桶](storage.md#verify-the-destination)

启动恢复后的应用。Compose 会执行待处理的迁移。切换流量前，核对当前目录版本与备份是否一致，并在浏览器中检查站点。[浏览器检查](testing.md#verify-in-a-browser)

```sh
restore_pc up -d --build --wait
restored=$(restore_pc exec -T postgres psql -U catalog_owner -d catalog -Atqc 'SELECT version_id FROM active_catalog')
test "$restored" = "$(cat "$backup_dir/active-version")"
```
