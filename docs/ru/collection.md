# Редактирование коллекции и вишлиста

[Документация](README.md#документация)

[English](../en/collection.md) · **Русский** · [简体中文](../zh/collection.md)

Храните замеры, учётные данные и резервные копии вне репозитория. Публичный API включает сохранённые образцы и записи вишлиста, чтобы сайт работал офлайн.

Запустите локальный стек и откройте CLI владельца в терминале.

```sh
docker compose -f deploy/local/docker-compose.yml run --rm --no-deps catalog-init collection Fe
docker compose -f deploy/local/docker-compose.yml run --rm --no-deps catalog-init wishlist Fe
```

Опустите символ, чтобы выбрать элемент в форме. Для текстовых подсказок добавьте `--accessible`. Форма коллекции загружает текущий образец. В форме вишлиста можно добавить вариант или выбрать существующий. После подтверждения команда сохранит изменения в PostgreSQL и активирует версию каталога, которую браузер сможет скачать для офлайна. На сервере вместо локальной команды Compose используйте функцию `pc`. [Команды для серверного Compose](deployment.md#production-compose)

Чтобы прикрепить замер, смонтируйте исходный XML только для чтения и укажите его путь внутри контейнера в поле спектра.

```sh
docker compose -f deploy/local/docker-compose.yml run --rm --no-deps \
  -v "/absolute/path/measurement.xml:/input/measurement.xml:ro" \
  catalog-init collection U
```

Перед сохранением CLI проверяет XML и его контрольную сумму в MinIO. Оставьте поле спектра пустым, чтобы сохранить текущий замер. В PostgreSQL хранится ссылка на объект, а браузер строит график по исходному XML.
