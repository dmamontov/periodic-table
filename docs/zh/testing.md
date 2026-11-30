# 运行测试

[文档](README.md#文档)

[English](../en/testing.md) · [Русский](../ru/testing.md) · **简体中文**

## 运行代码检查

从仓库根目录运行以下命令。前端 CI 检查类型、ESLint 规则和 Vitest 覆盖率阈值。Go CI 运行竞态检测和 `go vet`，并使用 golangci-lint 2.13.0 检查 Go 代码、使用 Squawk 2.68.0 检查 PostgreSQL 迁移。将两个工具加入 PATH 即可在本地运行相同检查。 [golangci-lint](https://golangci-lint.run/docs/welcome/install/local/) · [Squawk](https://squawkhq.com/docs/)

```sh
pnpm check
pnpm build
(cd apps/backend && go test -race -coverpkg=./internal/...,./migrations ./tests/... && go vet ./...)
make lint-go
make lint-sql
```

## 重新生成 gRPC-Web 客户端

修改 protobuf 契约时，安装 Buf 和 [buf.gen.yaml](../../proto/buf.gen.yaml) 中的三个生成器，再生成 Go 和 TypeScript 客户端。

```sh
(cd proto && buf lint && buf generate)
```

## 在 Docker Compose 中测试目录

```sh
make test-catalog-compose
```

Go 测试 `TestCatalogCompose` 检查 SQL 升级和回滚、S3 上传失败后的目录激活、收藏和愿望清单的编辑，以及 nginx 上的 gRPC-Web 路由和限流。默认端口为 13004。Make 命令启用 `catalog_integration` 构建标签。[Go 测试入口](../../apps/backend/tests/integration/compose_test.go)

## 测试浏览器和离线模式

```sh
pnpm install --frozen-lockfile
pnpm --dir apps/web exec playwright install chromium
make test-e2e
```

Playwright 测试在 Chromium 中下载目录，断开网络后检查直接访问页面、加载图片、绘制能谱和下载原始 XML。默认端口为 13003。CI 使用 `--with-deps` 安装 Chromium，测试失败时上传跟踪记录和 Compose 日志。查看本地跟踪记录时，运行 `pnpm --dir apps/web exec playwright show-trace test-results/TEST_DIRECTORY/trace.zip`。 [Playwright 测试](../../apps/web/tests/e2e/catalog.spec.ts) · [CI 配置](../../.github/workflows/ci.yml)

两组测试分别创建并清理自己的 Compose 项目和数据卷，共用合成样本和能谱。默认端口被占用时，请设置 `TEST_WEB_PORT`。

<a name="verify-in-a-browser"></a>

## 在浏览器中检查运行中的站点

1. 使用新的浏览器配置打开网站。在 **Network** 中找到发往 `/api/catalog/version` 和 `/api/catalog/snapshot` 的 POST 请求。确认两者均返回 HTTP 200，且内容类型为 `application/grpc-web+proto`。
2. 在 **Console** 中确认 `document.documentElement.dataset.offline` 的值变为 `"ready"`。
3. 在 **Network** 中切换到 **Offline**。保持 DevTools 打开，在同一标签页中访问 `/element/fe`，确认照片可以加载。如果收藏中有能谱，打开对应的元素，检查图表并下载 XML。
