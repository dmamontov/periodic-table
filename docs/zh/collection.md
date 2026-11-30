# 编辑收藏和愿望清单

[文档](README.md#文档)

[English](../en/collection.md) · [Русский](../ru/collection.md) · **简体中文**

请将测量文件、凭据和备份保存在 Git 仓库之外。公开 API 会提供已保存的收藏记录和愿望清单，以支持离线访问。

启动本地服务，然后在终端中运行维护命令。

```sh
docker compose -f deploy/local/docker-compose.yml run --rm --no-deps catalog-init collection Fe
docker compose -f deploy/local/docker-compose.yml run --rm --no-deps catalog-init wishlist Fe
```

省略元素符号即可在表单中选择元素。添加 `--accessible` 可使用文本提示。收藏表单会读取当前样品。愿望清单表单支持添加候选项或编辑已有候选项。确认后，命令会将数据保存到 PostgreSQL 并启用新目录版本，浏览器可以下载该版本供离线使用。在服务器上，用 `pc` 函数代替本地 Compose 命令。[生产 Compose 命令](deployment.md#production-compose)

要附加测量文件，请以只读方式挂载原始 XML，并在频谱字段中输入容器内的文件路径。

```sh
docker compose -f deploy/local/docker-compose.yml run --rm --no-deps \
  -v "/absolute/path/measurement.xml:/input/measurement.xml:ro" \
  catalog-init collection U
```

保存前，CLI 会检查 XML，并校验 MinIO 中对象的校验和。将频谱字段留空即可保留原测量。PostgreSQL 保存对象引用，浏览器使用原始 XML 绘制图表。
