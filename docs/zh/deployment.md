# 部署到一台 Linux 服务器

[文档](README.md#文档)

[English](../en/deployment.md) · [Русский](../ru/deployment.md) · **简体中文**

在 Linux 服务器上安装 Docker、Compose 2.23.1+、Make 和 OpenSSL。将域名指向服务器并克隆仓库。

## 1. 准备数据盘

首次部署时，将独立数据盘挂载到 `/srv/data` 并配置开机挂载。从仓库根目录运行以下命令。升级时沿用现有的数据目录和凭据。

```sh
(
  set -eu
  mountpoint -q /srv/data
  sudo install -d -m 0750 /srv/data/periodic-table/postgres
  sudo install -d -m 0750 -o 65532 -g 65532 /srv/data/periodic-table/minio
  sudo install -d -m 0700 -o "$(id -u)" -g "$(id -g)" /etc/periodic
  mkdir -m 0700 /etc/periodic/secrets
  umask 022
  for name in postgres-owner postgres-reader minio-root; do
    openssl rand -hex 32 > "/etc/periodic/secrets/$name"
  done
  for role in reader writer; do
    secret=$(openssl rand -hex 20)
    printf '[default]\naws_access_key_id = catalog-%s\naws_secret_access_key = %s\n' \
      "$role" "$secret" > "/etc/periodic/secrets/s3-$role.aws"
  done
  install -m 0600 deploy/prod/env.example /etc/periodic/compose.env
)
```

在 `/etc/periodic/compose.env` 中设置 `CATALOG_DATA_DIR=/srv/data/periodic-table`，将 `CATALOG_IMAGE_TAG` 设为发布标签，将 `VITE_SITE_URL` 设为 HTTPS 地址。按需修改 `WEB_PORT`。站点标题与收藏名称的默认值见 [apps/web/.env](../../apps/web/.env)。

## 2. 构建并启动

```sh
mountpoint -q /srv/data && make prod-config && make prod-build && make prod-up
make prod-ps
```

Compose 会应用迁移并初始化 MinIO。启动失败时，用 `make prod-logs` 查看日志。

## 3. 启用 HTTPS

开放 TCP 80 和 443 端口。在同一台服务器的 Caddy 中添加以下配置，并替换域名和端口。

```caddyfile
table.example.com {
    reverse_proxy 127.0.0.1:3003
}
```

```sh
sudo caddy validate --config /etc/caddy/Caddyfile
sudo systemctl reload caddy
```

保留 nginx 的缓存响应头。使用 Nginx Proxy Manager 时，请关闭站点的 **Cache Assets**。[浏览器检查](testing.md#verify-in-a-browser)

<a name="production-compose"></a>

## 服务器命令

执行收藏、S3 或备份命令前，在同一个终端中定义 `pc`。

```sh
pc() {
  docker compose -p periodic-prod --env-file /etc/periodic/compose.env \
    -f deploy/prod/docker-compose.yml "$@"
}
```

若 S3 故障中断初始化，恢复访问后运行 `pc run -T --rm --no-deps catalog-init migrate up`。如果 nginx 日志只显示代理 IP，在 [real IP 模块](https://nginx.org/en/docs/http/ngx_http_realip_module.html)中指定可信代理地址，让 API 按客户端限流。
