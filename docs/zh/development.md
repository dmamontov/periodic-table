# 本地运行

[文档](README.md#文档)

[English](../en/development.md) · [Русский](../ru/development.md) · **简体中文**

安装 Docker 和 Compose 2.23.1+ 插件，克隆仓库并启动本地环境。[安装 Docker Compose](https://docs.docker.com/compose/install/)

```sh
git clone https://github.com/dmamontov/periodic-table.git
cd periodic-table
docker compose -f deploy/local/docker-compose.yml up -d --build --wait
docker compose -f deploy/local/docker-compose.yml ps -a
curl --fail --silent --output /dev/null http://localhost:3003/
```

打开 [localhost:3003](http://localhost:3003)。在空数据库中，[参考数据迁移](../../apps/backend/migrations/000002_seed_public_catalog.up.sql) 写入 118 种元素、354 条翻译、同位素、生产国和公开媒体清单。PostgreSQL 保存类型化记录。Go 在处理 gRPC-Web 请求时在内存中组装 v1 protobuf 响应。任务 `catalog-init` 将公开文件上传到 S3，校验哈希后激活参考目录。新环境中的收藏为空。`catalog-init` 应以状态码 0 退出。现有环境会继续使用已激活的版本。

```sh
docker compose -f deploy/local/docker-compose.yml logs --tail=100 catalog-init api
docker compose -f deploy/local/docker-compose.yml exec -T postgres psql -U catalog_owner -d catalog -Atc \
  'SELECT a.version_id, (SELECT count(*) FROM elements WHERE version_id = a.version_id) FROM active_catalog a'
docker compose -f deploy/local/docker-compose.yml exec -T api wget -q -O /dev/null http://127.0.0.1:8080/readyz
```

`docker compose -f deploy/local/docker-compose.yml down` 停止服务并保留数据卷。端口 3003 被占用时，可设置 `WEB_PORT=3303`。也可以使用 `make local-up`、`make local-ps`、`make local-logs` 和 `make local-down`。

## 前端开发

安装 Node.js 22.18 或更新版本、pnpm 10.17.1 和 Go 1.24.2 或更新版本。保持 Compose 运行，在另一终端启动 Vite。

```sh
pnpm install --frozen-lockfile
CATALOG_API_URL=http://localhost:3003 pnpm dev
```

在 [localhost:5173](http://localhost:5173) 开发，页面会热更新。请在端口 3003 的 nginx 构建上测试 Service Worker 和离线缓存。Web 容器运行 nginx，镜像构建阶段使用 Node 和 Go。

Go 代码位于 [`apps/backend`](../../apps/backend)。`internal/delivery` 处理 gRPC-Web 和 HTTP 请求。`internal/usecases/catalog` 负责公开目录初始化和维护人员的编辑操作。`internal/repository` 包含 PostgreSQL 和 S3 的访问代码。Go 测试在 [`apps/backend/tests`](../../apps/backend/tests) 中按源码包路径排列。
