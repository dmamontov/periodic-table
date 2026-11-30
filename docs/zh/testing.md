# 运行测试

[文档](README.md#文档)

[English](../en/testing.md) · [Русский](../ru/testing.md) · **简体中文**

## 本地检查

安装[开发工具](development.md#前端开发)，在仓库根目录运行以下命令。

```sh
pnpm install --frozen-lockfile
make check
```

`make test` 运行快速测试，`make build` 构建应用。

## 集成测试与浏览器测试

启动 Docker，再运行以下命令。

```sh
make test-catalog-compose
pnpm --dir apps/web exec playwright install chromium
make test-e2e
```

- **Go Compose** 检查数据库迁移、MinIO 和管理 CLI，使用 13004 端口。[Go 测试](../../apps/backend/tests/integration/compose_test.go)
- **Playwright** 检查目录加载与离线访问，使用 13003 端口。Linux 缺少系统库时，可以在安装 Chromium 时添加 `--with-deps`。[浏览器测试](../../apps/web/tests/e2e/catalog.spec.ts)

两组测试各自启动临时环境并使用合成数据。使用 `TEST_WEB_PORT` 修改端口。浏览器测试失败时，日志和跟踪记录保存在 `apps/web/test-results/`。

用 `make lint-go` 和 `make lint-sql` 运行检查。修改 protobuf 契约后，安装 Buf 和[所需的生成器](../../proto/buf.gen.yaml)，再运行 `(cd proto && buf lint && buf generate)`。

<a name="verify-in-a-browser"></a>

## 检查运行中的网站

1. 用新的浏览器配置打开网站。在 DevTools 中确认 `/api/catalog/version` 和 `/api/catalog/snapshot` 均返回 HTTP 200，并且 `document.documentElement.dataset.offline` 变为 `"ready"`。
2. 在 **Network** 中切换到 **Offline**，在同一标签页中打开 `/element/fe`。确认照片能够加载。如果收藏中有能谱，检查图表和 XML 下载。
