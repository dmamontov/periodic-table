# 本地运行

[文档](README.md#文档)

[English](../en/development.md) · [Русский](../ru/development.md) · **简体中文**

## 启动网站

安装 Git、Make 和带 Compose 2.23.1+ 的 Docker。

```sh
git clone https://github.com/dmamontov/periodic-table.git
cd periodic-table
make local-up
```

打开 [localhost:3003](http://localhost:3003)。新环境会加载公开目录，收藏初始为空。如果 3003 端口已被占用，运行 `WEB_PORT=3303 make local-up`。

- `make local-ps` 查看容器状态。`catalog-init` 应以状态码 0 退出。
- `make local-logs` 查看日志。`make local-down` 停止服务并保留数据卷。

## 前端开发

安装 Node.js 22.18+、pnpm 10.17.1 和 Go 1.24.2+。保持 Compose 运行，在另一个终端启动 Vite。

```sh
pnpm install --frozen-lockfile
CATALOG_API_URL=http://localhost:3003 pnpm dev
```

在 [localhost:5173](http://localhost:5173) 使用热更新。用 Compose 中的网站测试离线模式。如果修改了 `WEB_PORT`，请在 `CATALOG_API_URL` 中使用同一端口。
