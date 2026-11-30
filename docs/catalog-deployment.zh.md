# 部署和维护 Periodic Table

[English](catalog-deployment.md) · [Русский](catalog-deployment.ru.md) · 简体中文

你可以在电脑或一台 Linux 服务器上运行元素目录。nginx 提供 Vue 构建产物，并将 gRPC-Web 和媒体请求转发给 Go。PostgreSQL 保存目录版本，MinIO 提供 S3 接口，存储照片、光谱和晶格图。

## 目录

- [本地运行](#本地运行)
- [运行测试](#运行测试)
- [在 Git 仓库外保存收藏数据](#在-git-仓库外保存收藏数据)
- [部署到一台 Linux 服务器](#部署到一台-linux-服务器)
- [迁移 S3 存储桶](#迁移-s3-存储桶)
- [备份和恢复](#备份和恢复)

## 本地运行

安装 Docker 和 Compose 2.23.1+ 插件，克隆仓库并启动本地环境。[安装 Docker Compose](https://docs.docker.com/compose/install/)

```sh
git clone https://github.com/dmamontov/periodic-table.git
cd periodic-table
docker compose -f deploy/local/docker-compose.yml up -d --build --wait
docker compose -f deploy/local/docker-compose.yml ps -a
curl --fail --silent --output /dev/null http://localhost:3003/
```

打开 [localhost:3003](http://localhost:3003)。在空数据库中，[参考数据迁移](../apps/backend/migrations/000002_seed_public_catalog.up.sql) 写入 118 种元素、354 条翻译、同位素、生产国和公开媒体清单。PostgreSQL 保存类型化记录。Go 在处理 gRPC-Web 请求时在内存中组装 v1 protobuf 响应。任务 `catalog-init` 将公开文件上传到 S3，校验哈希后激活参考目录。新环境中的收藏为空。`catalog-init` 应以状态码 0 退出。现有环境会继续使用已激活的版本。

```sh
docker compose -f deploy/local/docker-compose.yml logs --tail=100 catalog-init api
docker compose -f deploy/local/docker-compose.yml exec -T postgres psql -U catalog_owner -d catalog -Atc \
  'SELECT a.version_id, (SELECT count(*) FROM elements WHERE version_id = a.version_id) FROM active_catalog a'
docker compose -f deploy/local/docker-compose.yml exec -T api wget -q -O /dev/null http://127.0.0.1:8080/readyz
```

`docker compose -f deploy/local/docker-compose.yml down` 停止服务并保留数据卷。端口 3003 被占用时，可设置 `WEB_PORT=3303`。也可以使用 `make local-up`、`make local-ps`、`make local-logs` 和 `make local-down`。

### 前端开发

安装 Node.js 22.18 或更新版本、pnpm 10.17.1 和 Go 1.24.2 或更新版本。保持 Compose 运行，在另一终端启动 Vite。

```sh
pnpm install --frozen-lockfile
CATALOG_API_URL=http://localhost:3003 pnpm dev
```

在 [localhost:5173](http://localhost:5173) 开发，页面会热更新。请在端口 3003 的 nginx 构建上测试 Service Worker 和离线缓存。Web 容器运行 nginx，镜像构建阶段使用 Node 和 Go。

Go 代码位于 [`apps/backend`](../apps/backend)。`internal/delivery` 处理 gRPC-Web 和 HTTP 请求。`internal/usecases/catalog` 负责导入、发布和导出。`internal/repository` 包含 PostgreSQL 和 S3 的访问代码。Go 测试在 [`apps/backend/tests`](../apps/backend/tests) 中按源码包路径排列。

## 运行测试

从仓库根目录运行以下命令。前端 CI 检查类型、ESLint 规则和 Vitest 覆盖率阈值。Go CI 运行竞态检测和 `go vet`，并使用 golangci-lint 2.13.0 检查 Go 代码、使用 Squawk 2.68.0 检查 PostgreSQL 迁移。将两个工具加入 PATH 即可在本地运行相同检查。 [golangci-lint](https://golangci-lint.run/docs/welcome/install/local/) · [Squawk](https://squawkhq.com/docs/)修改 protobuf 契约时，安装 Buf 和 [buf.gen.yaml](../proto/buf.gen.yaml) 中的三个生成器，再生成 Go 和 TypeScript 客户端。

```sh
pnpm check
pnpm build
(cd apps/backend && go test -race -coverpkg=./internal/...,./migrations ./tests/... && go vet ./...)
make lint-go
make lint-sql
(cd proto && buf lint && buf generate)
```

### 端到端测试 PostgreSQL、S3 和浏览器

测试脚本会短暂发布一个**合成**收藏，然后切回公开参考版本。请使用独立的临时 Compose 项目，避免影响其他环境。在仓库外安装 Playwright。Linux 上可与 CI 一样，通过 `playwright install --with-deps chromium` 安装 Chromium 的系统依赖。

```sh
browser_tools=$(mktemp -d)
npm install --prefix "$browser_tools" --no-save playwright@1.56.1
"$browser_tools/node_modules/.bin/playwright" install chromium

export COMPOSE_PROJECT_NAME=periodic-browser-test WEB_PORT=3303
export SITE_URL=http://localhost:3303
export PLAYWRIGHT_MODULE="$browser_tools/node_modules/playwright"

sh scripts/catalog-compose-test.sh --fresh
docker compose -f deploy/local/docker-compose.yml down --volumes
unset COMPOSE_PROJECT_NAME WEB_PORT SITE_URL PLAYWRIGHT_MODULE
```

安装 Playwright 后，`PLAYWRIGHT_MODULE="$browser_tools/node_modules/playwright" make test-e2e` 会运行相同的测试并清理临时项目。如果端口 13003 被占用，请设置 `TEST_WEB_PORT`。

脚本先在目录激活前执行 SQL 迁移，再模拟 S3 端点不可用的情况并重试初始化。后续步骤验证导入和导出、发布失败、gRPC-Web、离线路由、原始 XML、API 限流和媒体访问。手动测试时，用全新的浏览器配置访问构建后的站点。在开发者工具中找到发往 `/api/catalog.v1.CatalogService/` 的 POST 请求，确认响应类型是 `application/grpc-web+proto`。等到 `document.documentElement.dataset.offline` 返回 `"ready"`，切换到 Offline，再访问 `/element/fe` 检查照片。若测试目录包含测量记录，再打开 `/collection`，检查图表并下载原始 XML。[CI 工作流](../.github/workflows/ci.yml)

## 在 Git 仓库外保存收藏数据

将样品记录、购入历史、愿望清单、RadiaCode 测量文件和数据库备份保存在仓库外。访问者可以通过公开 API 下载已发布的数据，在离线时使用。发布前请从待发布版本中移除私人备注。

```sh
umask 077
export CATALOG_DRAFT_DIR="$HOME/.local/share/periodic-table/draft"
mkdir -p "$(dirname "$CATALOG_DRAFT_DIR")"
go run ./apps/backend/cmd/periodic catalog seed "$CATALOG_DRAFT_DIR"
```

用 `catalog seed` 创建草稿，其中包含可编辑的 `catalog.json` 和公开媒体。编辑现有收藏时，用 `periodic catalog export VERSION DIRECTORY` 将该版本导出到新目录，或从可移植备份开始。

```sh
go run ./apps/backend/cmd/periodic spectrum /path/to/measurement.xml example-spectrum
go run ./apps/backend/cmd/periodic collection Fe
```

CLI 校验测量文件，再将原始 XML 复制到 `media/collection-spectra/`。在 `collection.Fe.spectrum.id` 中填入 `example-spectrum`，并在 `filename` 中填入下载文件名。需要背景测量时，导入它的 XML，并在 `backgroundSpectrumId` 中填写去掉扩展名的文件名。收藏编辑功能通过 `$VISUAL` 或 `$EDITOR` 打开所选元素的 JSON。浏览器和下载链接使用同一份 XML。

### 校验、导入和发布

以下命令使用本地 Compose 环境。在服务器上，请将 `docker compose -f deploy/local/docker-compose.yml` 换成下文的 `pc` 函数。

```sh
docker compose -f deploy/local/docker-compose.yml run -T --rm --no-deps \
  --user "$(id -u):$(id -g)" -v "$CATALOG_DRAFT_DIR:/draft:ro" \
  catalog-init catalog validate /draft

version=$(docker compose -f deploy/local/docker-compose.yml run -T --rm --no-deps \
  --user "$(id -u):$(id -g)" -v "$CATALOG_DRAFT_DIR:/draft:ro" \
  catalog-init catalog import /draft)

docker compose -f deploy/local/docker-compose.yml run -T --rm --no-deps catalog-init catalog publish "$version"
```

将 `catalog.json` 和媒体作为一个草稿导入。重复导入会得到相同的版本 ID。发布时会检查 S3 对象，然后在 PostgreSQL 事务中切换活动版本。备份时保存这个 ID。如需回到此前发布的版本，用同一个 CLI 执行 `catalog rollback VERSION`。

## 部署到一台 Linux 服务器

准备装有 Docker Engine 和 Compose 2.23.1+ 插件的 Linux 服务器、域名和独立的数据盘。示例在同一台服务器上运行 HTTPS 反向代理。将域名指向服务器，并开放入站 TCP 端口 80 和 443。构建前，在你的 fork 中修改 `apps/web/src/data/site-url.json`，让站点地图和分享信息使用自己的域名。[Docker Compose 生产部署](https://docs.docker.com/compose/how-tos/production/)

### 准备数据盘和凭据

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
CATALOG_IMAGE_TAG=v1.0.1
WEB_PORT=3003
```

生产配置挂载 `CATALOG_DATA_DIR` 下已有的 `postgres` 和 `minio` 子目录。PostgreSQL 镜像初始化空数据目录时会执行 `deploy/postgres.sql`，创建 API 的只读角色。若其他项目也使用同一块磁盘，为每个项目分配独立子目录。PostgreSQL 和 S3 不向主机发布端口。[生产 Compose 配置](../deploy/prod/docker-compose.yml) · [绑定挂载选项](https://docs.docker.com/reference/compose-file/services/#volumes) · [PostgreSQL 镜像初始化](https://hub.docker.com/_/postgres)

### 启动第一个版本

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

### 在 nginx 前启用 HTTPS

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

按前文步骤检查 HTTPS 访问和离线功能。如果 nginx 日志中只能看到代理的 IP，所有通过代理的请求会共享该 IP 的 API 限额。可以将配置片段以只读方式挂载到 `/etc/nginx/conf.d/`，设置 `real_ip_header X-Forwarded-For;`，并用 `set_real_ip_from` 指定 nginx 看到的可信代理地址。Web 端口继续仅绑定在环回地址，验证客户端无法用自定义请求头伪造地址。媒体使用独立缓存，无需计入目录 RPC 的限额。[Caddy 代理请求头](https://caddyserver.com/docs/caddyfile/directives/reverse_proxy#defaults) · [nginx real IP 模块](https://nginx.org/en/docs/http/ngx_http_realip_module.html)

### 回滚目录发布

运行 `pc run -T --rm --no-deps catalog-init catalog rollback VERSION` 可重新激活已发布的目录版本。请在临时数据库中测试 `migrate down`。每个 SQL 迁移都有对应的 `.down.sql` 文件。

## 迁移 S3 存储桶

公开媒体文件位于[参考数据迁移目录](../apps/backend/migrations/000002/media)。[SQL 数据迁移](../apps/backend/migrations/000002_seed_public_catalog.up.sql)记录文件的哈希值、大小和类型。`migrate up` 使用条件写入创建 `catalog/<sha256>` 键，然后回读文件验证哈希值。中断后重试时，已上传的文件可以复用。回滚 SQL 或切换目录版本后，S3 会保留这些对象供其他版本使用。[S3 条件写入](https://docs.aws.amazon.com/AmazonS3/latest/userguide/conditional-writes.html) · [S3 上传校验](https://docs.aws.amazon.com/AmazonS3/latest/userguide/checking-object-integrity-upload.html)

为两个 MinIO 实例配置名为 `catalog-old` 和 `catalog-new` 的私有 rclone remote。在目标环境运行 `s3-init` 创建存储桶。在下列命令中使用配置的存储桶名称。首次复制可以在站点运行时执行。最后一次复制和验证前，请暂停目录导入和发布。

```sh
rclone copy --metadata --immutable --dry-run catalog-old:catalog/catalog catalog-new:catalog/catalog
rclone copy --metadata --immutable catalog-old:catalog/catalog catalog-new:catalog/catalog
rclone check --download --one-way catalog-old:catalog/catalog catalog-new:catalog/catalog
```

用 SQL 清单核对目标端数据。在 AWS CLI 配置中为目标设定私有端点和区域，提供商要求时启用 path-style 寻址。替换示例中的桶名和配置名称。`rclone check --download` 会比较两端的内容，下列循环会校验已发布目录版本中每个键的元数据和 SHA-256。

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

使用独立的 `CATALOG_DATA_DIR` 和端口启动另一个 Compose 项目。切换流量前，使用维护 CLI 导出活动目录，并在新的浏览器配置中验证 HTTPS。验证结束前，请保留源存储桶及其访问权限。[rclone copy](https://rclone.org/commands/rclone_copy/) · [rclone check](https://rclone.org/commands/rclone_check/)

## 备份和恢复

暂停目录导入和发布，保存数据库转储及对应的 S3 对象，并存放在独立的备份位置。PostgreSQL 的 custom 格式支持查看归档内容并通过 `pg_restore` 恢复。可移植导出包含一个目录版本，下载时会验证每个对象的 SHA-256。若要恢复整个数据库，请将所有对象及其元数据复制到备份存储桶。[PostgreSQL pg_dump](https://www.postgresql.org/docs/17/app-pgdump.html) · [PostgreSQL pg_restore](https://www.postgresql.org/docs/17/app-pgrestore.html)

```sh
umask 077
backup_dir=$(mktemp -d "$HOME/.periodic-backup.XXXXXX")
active=$(pc exec -T postgres psql -U catalog_owner -d catalog -Atc 'SELECT version_id FROM active_catalog')
printf '%s\n' "$active" > "$backup_dir/active-version"
pc exec -T postgres pg_dump -U catalog_owner -Fc catalog > "$backup_dir/catalog.pg.dump"
pc exec -T postgres pg_restore --list < "$backup_dir/catalog.pg.dump"
pc run -T --rm --no-deps --user "$(id -u):$(id -g)" \
  -v "$backup_dir:/out" catalog-init catalog export "$active" /out/draft
```

参照生产配置创建 `/etc/periodic/restore.env`。使用新的数据目录、独立的备份桶凭据或空的恢复桶，以及未占用的 `WEB_PORT`。启动 PostgreSQL 和 S3。使用 `pg_restore --exit-on-error --no-owner --no-privileges` 将数据载入已完成初始化的空数据库。核对 PostgreSQL 初始化脚本中的读取权限。恢复对应的 S3 对象，按前述步骤校验，再运行待执行的迁移并启动应用。核对活动版本，进行浏览器冒烟测试后再切换线上流量。若手头只有可移植草稿，可将其导入新环境并发布，以恢复该版本。

```sh
restore_pc() {
  docker compose -p periodic-restore --env-file /etc/periodic/restore.env \
    -f deploy/prod/docker-compose.yml "$@"
}
restore_pc up -d --wait postgres s3
restore_pc exec -T postgres pg_restore --exit-on-error --no-owner --no-privileges \
  -U catalog_owner -d catalog < "$backup_dir/catalog.pg.dump"
```
