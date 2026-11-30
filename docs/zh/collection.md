# 编辑收藏和愿望清单

[文档](README.md#文档)

[English](../en/collection.md) · [Русский](../ru/collection.md) · **简体中文**

启动[本地环境](development.md)，在交互式终端运行所需命令。

```sh
docker compose -f deploy/local/docker-compose.yml run --rm --no-deps catalog-init collection Fe
docker compose -f deploy/local/docker-compose.yml run --rm --no-deps catalog-init wishlist Fe
```

省略 `Fe` 即可在表单中选择元素。用 `--accessible` 启用文本提示。在服务器上，用 `pc` 代替本地 Compose 命令的前缀。[服务器命令](deployment.md#production-compose)

## 添加能谱

```sh
docker compose -f deploy/local/docker-compose.yml run --rm --no-deps \
  -v "/absolute/path/measurement.xml:/input/measurement.xml:ro" \
  catalog-init collection U
```

在表单中填写 `/input/measurement.xml`。留空可保留现有测量。已保存的记录和能谱可通过公开 API 访问。请在 Git 之外保存原始测量文件和备份。
