[English](../../README.md) · [Русский](../ru/README.md) · **简体中文**

# 化学元素周期表

包含 118 种元素的离线周期表，支持记录样品和查看 RadiaCode 能谱。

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

打开 [localhost:3003](http://localhost:3003)。本地环境会加载公开目录，收藏初始为空。用 `make local-down` 停止服务并保留数据。

## 文档

[本地开发](development.md) · [测试](testing.md) · [收藏](collection.md) · [服务器部署](deployment.md) · [S3](storage.md) · [备份](backups.md)

## 参与贡献

发现错误时，请[提交 issue](https://github.com/dmamontov/periodic-table/issues)，写明元素、复现步骤或数据来源。提交 pull request 前运行 `make check`。

## 数据与许可证

参考性质、安全标识、照片和生产数据来自 PubChem、维基百科和美国地质调查局《矿产品概要》等公开来源。产地地图使用 [@svg-maps/world](https://github.com/VictorCazanave/svg-maps)（CC BY 4.0）。在线演示中的伽马能谱由收藏者测得。

项目代码采用 [MIT 许可证](../../LICENSE)。参考数据和图片可能适用各自的使用条款。
