[English](../../README.md) · [Русский](../ru/README.md) · **简体中文**

# 化学元素周期表

查阅全部 118 种元素的物理性质、同位素、晶体结构和产地地图。记录实物样品、入藏历史和 RadiaCode 伽马能谱。首次下载完整目录后，网站可离线使用，界面提供英语、俄语和简体中文。

[在线演示](https://periodic.mamontov.tech) · [维护指南](#文档)

<table>
<tr>
<td><a href="../screenshots/demo-zh.jpg"><img src="../screenshots/demo-zh.jpg" width="270" alt="元素周期表"></a></td>
<td><a href="../screenshots/demo-zh-element.jpg"><img src="../screenshots/demo-zh-element.jpg" width="270" alt="元素卡片"></a></td>
<td><a href="../screenshots/demo-zh-collection.jpg"><img src="../screenshots/demo-zh-collection.jpg" width="270" alt="收藏侧边栏"></a></td>
</tr>
</table>

## 快速开始

安装 Git、带 Compose 2.23.1+ 的 Docker 以及 Make。

```sh
git clone https://github.com/dmamontov/periodic-table.git
cd periodic-table
make local-up
```

打开 [http://localhost:3003](http://localhost:3003)。本地环境包含 nginx、Go API、PostgreSQL 和 MinIO。[SQL 迁移](../../apps/backend/migrations/000002_seed_public_catalog.up.sql)将公开参考数据写入 PostgreSQL 的类型化表。初始化任务验证 S3 中的文件，然后发布目录。收藏初始为空。运行 `make local-down` 可停止服务并保留本地数据卷。

## 常用命令

构建和检查需要 Node.js、pnpm 和 Go。版本要求见[本地运行指南](development.md)。

| 命令 | 用途 |
|---|---|
| `make local-ps` | 查看本地服务与初始化任务的状态 |
| `make local-logs` | 跟踪本地服务日志 |
| `make check` | 运行类型检查、代码检查、前端覆盖率、Go 竞态测试和 vet |
| `make lint-go` | 运行与 CI 相同的 Go 检查 |
| `make lint-sql` | 用 Squawk 检查 PostgreSQL 迁移 |
| `make test-catalog-compose` | 在 Compose 中测试目录、PostgreSQL、MinIO 和 nginx |
| `make test-e2e` | 在 Chromium 中测试 gRPC-Web 和离线模式 |
| `make build` | 构建前端并编译 Go CLI |

## 文档

- [本地运行](development.md) · [运行测试](testing.md) · [编辑收藏和愿望清单](collection.md) · [部署到一台 Linux 服务器](deployment.md) · [迁移 S3 存储桶](storage.md) · [备份和恢复](backups.md)
- [本地 Compose](../../deploy/local/docker-compose.yml)和[生产 Compose](../../deploy/prod/docker-compose.yml)。生产环境从文件读取密钥，并把数据写入指定磁盘。
- [Vue 和 nginx](../../apps/web)、[Go 后端、CLI 和迁移](../../apps/backend)、[gRPC-Web 接口定义](../../proto)。

## 参与贡献

遇到错误或发现参考数据需要修正时，请提交 [issue](https://github.com/dmamontov/periodic-table/issues)。写明元素、复现步骤，以及适用的资料来源。提交 pull request 前运行 `make check`。测量文件、密钥和数据库备份应存放在 Git 之外。

## 数据与许可证

参考性质、安全标识、照片和生产数据来自 PubChem、维基百科和美国地质调查局《矿产品概要》等公开来源。产地地图使用 [@svg-maps/world](https://github.com/VictorCazanave/svg-maps)（CC BY 4.0）。在线演示中的伽马能谱由收藏者测得。

项目代码采用 [MIT 许可证](../../LICENSE)。参考数据和图片可能适用各自的使用条款。
