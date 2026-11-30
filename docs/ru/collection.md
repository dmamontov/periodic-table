# Редактирование коллекции и вишлиста

[Документация](README.md#документация)

[English](../en/collection.md) · **Русский** · [简体中文](../zh/collection.md)

Запустите [локальный стек](development.md) и выполните нужную команду в интерактивном терминале.

```sh
docker compose -f deploy/local/docker-compose.yml run --rm --no-deps catalog-init collection Fe
docker compose -f deploy/local/docker-compose.yml run --rm --no-deps catalog-init wishlist Fe
```

Уберите `Fe`, чтобы выбрать элемент в форме. Для текстовых подсказок добавьте `--accessible`. На сервере замените префикс локальной команды Compose на `pc`. [Серверные команды](deployment.md#production-compose)

## Как прикрепить спектр

```sh
docker compose -f deploy/local/docker-compose.yml run --rm --no-deps \
  -v "/absolute/path/measurement.xml:/input/measurement.xml:ro" \
  catalog-init collection U
```

Укажите в форме `/input/measurement.xml`. Пустое поле сохраняет текущий замер. Сохранённые записи и спектры доступны через публичный API. Храните исходные замеры и бэкапы вне Git.
