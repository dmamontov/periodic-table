# 部署到一台 Linux 服务器

[文档](README.md#文档)

[English](../en/deployment.md) · [Русский](../ru/deployment.md) · **简体中文**

准备装有 Docker Engine 和 Compose 2.23.1+ 插件的 Linux 服务器、域名和独立的数据盘。示例在同一台服务器上运行 HTTPS 反向代理。将域名指向服务器，并开放入站 TCP 端口 80 和 443。构建前，在 Compose 环境中设置 `VITE_SITE_URL`。站点地图、robots.txt 和分享元数据使用同一地址。[Docker Compose 生产部署](https://docs.docker.com/compose/how-tos/production/)

公开默认值保存在 `apps/web/.env`。本地构建时在 `apps/web/.env.local` 中覆盖这些值，构建镜像时使用 Compose 环境文件。使用 `VITE_SITE_TITLE_EN`、`VITE_SITE_TITLE_RU` 和 `VITE_SITE_TITLE_ZH` 设置各语言标题，使用 `VITE_COLLECTION_NAME_EN`、`VITE_COLLECTION_NAME_RU` 和 `VITE_COLLECTION_NAME_ZH` 设置收藏名称。修改后重新构建 Web 镜像。请将凭据保存在 `VITE_*` 之外。[Vite 环境变量](https://vite.dev/guide/env-and-mode.html)

## 准备数据盘和凭据

示例使用已挂载的 `/srv/data`。请配置服务器在启动时挂载磁盘。以下检查会在磁盘未挂载时中止部署。如果项目已在运行，继续使用原有数据路径和凭据。迁移磁盘时，先将 PostgreSQL 备份和对应的 S3 数据恢复到新磁盘，验证后再切换。指向空目录时，PostgreSQL 会初始化新的数据库。

```sh
mountpoint -q /srv/data || { echo 'Mount the data disk at /srv/data first' >&2; exit 1; }
findmnt --target /srv/data
sudo install -d -m 0750 /srv/data/periodic-table/postgres
sudo install -d -m 0750 -o 65532 -g 65532 /srv/data/periodic-table/minio
sudo install -d -m 0700 -o "$(id -u)" -g "$(id -g)" /etc/periodic
```

首次安装时，创建 PostgreSQL 和 MinIO 管理员的密码文件。仅允许部署账号访问该目录。Compose 会将每个文件挂载到使用它的容器中。[Compose secrets](https://docs.docker.com/compose/how-tos/use-secrets/)

```sh
mkdir -m 0700 /etc/periodic/secrets
(
    umask 022
    openssl rand -hex 32 > /etc/periodic/secrets/postgres-owner
    openssl rand -hex 32 > /etc/periodic/secrets/postgres-reader
    openssl rand -hex 32 > /etc/periodic/secrets/minio-root
)
install -m 0600 deploy/prod/env.example /etc/periodic/compose.env
```

创建 `s3-reader.aws` 和 `s3-writer.aws`，为两个账号使用不同的密钥。每个文件都使用 `[default]` 节，包含 `aws_access_key_id` 和 `aws_secret_access_key`。Compose 会在目录迁移前运行 `s3-init`，创建存储桶并分配两项 MinIO 权限策略。将受保护目录中的挂载文件权限设为 `0644`，并备份该目录。[MinIO 镜像](https://images.chainguard.dev/directory/image/minio/overview)

编辑 `/etc/periodic/compose.env`，使其符合你的服务器配置。

```dotenv
CATALOG_DATA_DIR=/srv/data/periodic-table
CATALOG_SECRETS_DIR=/etc/periodic/secrets
CATALOG_IMAGE_TAG=v1.0.8
WEB_PORT=3003
```

生产配置挂载 `CATALOG_DATA_DIR` 下已有的 `postgres` 和 `minio` 子目录。PostgreSQL 镜像初始化空数据目录时会执行 `deploy/postgres.sql`，创建 API 的只读角色。若其他项目也使用同一块磁盘，为每个项目分配独立子目录。PostgreSQL 和 S3 不向主机发布端口。[生产 Compose 配置](../../deploy/prod/docker-compose.yml) · [绑定挂载选项](https://docs.docker.com/reference/compose-file/services/#volumes) · [PostgreSQL 镜像初始化](https://hub.docker.com/_/postgres)

<a name="production-compose"></a>

## 构建并启动服务

检出要部署的版本，将其标签或提交填入 `CATALOG_IMAGE_TAG`。首次部署请使用空的 PostgreSQL 数据库和 MinIO 数据目录。可通过 `make prod-config`、`make prod-build` 和 `make prod-up` 检查配置、构建镜像与启动服务。

```sh
pc() {
  docker compose -p periodic-prod --env-file /etc/periodic/compose.env \
    -f deploy/prod/docker-compose.yml "$@"
}
mountpoint -q /srv/data || exit 1
pc config --quiet
pc build web api catalog-init
pc up -d --no-build --wait
pc ps -a
pc logs --tail=100 catalog-init api
pc exec -T api wget -q -O /dev/null http://127.0.0.1:8080/readyz
curl --fail --silent --output /dev/null http://127.0.0.1:3003/
```

PostgreSQL 和 S3 就绪后，运行 `pc run -T --rm --no-deps catalog-init migrate up`。Compose 启动时也会运行这条命令。它先应用 SQL 迁移，再向 S3 上传并验证公开文件。如果数据库还没有活动目录，它会激活参考目录。若 SQL 提交后 S3 不可用，请在恢复连接后重新运行。

## 在 nginx 前启用 HTTPS

请保留源站为 `/`、`/index.html` 和 `/sw.js` 提供的 Cache-Control 响应头。使用 Nginx Proxy Manager 时，请关闭该代理主机的 **Cache Assets**。由 Web 容器设置带版本文件的缓存头。

在主机上安装 Caddy，然后在 Caddyfile 中添加站点块，将 `table.example.com` 换成你的域名。网站、两种 gRPC-Web 请求和媒体通过同一源访问。检查 DNS，验证配置，再重载 Caddy。[Caddy 反向代理示例](https://caddyserver.com/docs/quick-starts/reverse-proxy)

```caddyfile
table.example.com {
    reverse_proxy 127.0.0.1:3003
}
```

```sh
sudo caddy validate --config /etc/caddy/Caddyfile
sudo systemctl reload caddy
curl --fail --silent --output /dev/null https://table.example.com/
```

检查 HTTPS 访问和离线功能。[浏览器检查](testing.md#verify-in-a-browser)

如果 nginx 日志中只能看到代理的 IP，所有通过代理的请求会共享该 IP 的 API 限额。可以将配置片段以只读方式挂载到 `/etc/nginx/conf.d/`，设置 `real_ip_header X-Forwarded-For;`，并用 `set_real_ip_from` 指定 nginx 看到的可信代理地址。Web 端口继续仅绑定在环回地址，验证客户端无法用自定义请求头伪造地址。媒体使用独立缓存，无需计入目录 RPC 的限额。[Caddy 代理请求头](https://caddyserver.com/docs/caddyfile/directives/reverse_proxy#defaults) · [nginx real IP 模块](https://nginx.org/en/docs/http/ngx_http_realip_module.html)

## 测试迁移回滚

运行 `make test-catalog-compose` 在临时数据库中测试 `migrate down`。每个 SQL 迁移都有对应的 `.down.sql` 文件。[集成测试](testing.md)
