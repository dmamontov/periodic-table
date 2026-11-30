[English](../../README.md) · **Русский** · [简体中文](../zh/README.md)

# Периодическая таблица химических элементов

Справочник по 118 элементам с физическими свойствами, изотопами, кристаллическими решётками и картами производства. Можно вести коллекцию образцов, записывать историю приобретений и просматривать гамма-спектры RadiaCode. После первой полной загрузки сайт работает офлайн. Интерфейс доступен на русском, английском и китайском.

[Демо](https://periodic.mamontov.tech) · [Руководство](#документация)

<table>
<tr>
<td><a href="../screenshots/demo-ru.jpg"><img src="../screenshots/demo-ru.jpg" width="270" alt="Периодическая таблица"></a></td>
<td><a href="../screenshots/demo-ru-element.jpg"><img src="../screenshots/demo-ru-element.jpg" width="270" alt="Карточка элемента"></a></td>
<td><a href="../screenshots/demo-ru-collection.jpg"><img src="../screenshots/demo-ru-collection.jpg" width="270" alt="Сайдбар коллекции"></a></td>
</tr>
</table>

## Быстрый старт

Установите Git, Docker с Compose 2.23.1+ и Make.

```sh
git clone https://github.com/dmamontov/periodic-table.git
cd periodic-table
make local-up
```

Откройте [http://localhost:3003](http://localhost:3003). Локальный стек запускает nginx, Go API, PostgreSQL и MinIO. [SQL-миграция](../../apps/backend/migrations/000002_seed_public_catalog.up.sql) записывает публичный справочник в типизированные таблицы PostgreSQL. Задача инициализации проверяет его файлы в S3 перед публикацией. Коллекция начинается с пустого списка. Команда `make local-down` останавливает сервисы и сохраняет тома.

## Команды

Для сборки и проверок установите Node.js, pnpm и Go. Версии указаны в [руководстве по локальному запуску](development.md).

| Команда | Назначение |
|---|---|
| `make local-ps` | Показать статус сервисов и задачи инициализации |
| `make local-logs` | Смотреть логи локального стека |
| `make check` | Проверить типы, линтинг и покрытие фронтенда, выполнить Go race-тесты и vet |
| `make lint-go` | Запустить Go-линтер, который использует CI |
| `make lint-sql` | Проверить миграции PostgreSQL с помощью Squawk |
| `make test-catalog-compose` | Проверить каталог, PostgreSQL, MinIO и nginx в Compose |
| `make test-e2e` | Проверить gRPC-Web и офлайн-режим в Chromium |
| `make build` | Собрать фронтенд и скомпилировать Go CLI |

## Документация

- [Локальный запуск](development.md) · [Тесты](testing.md) · [Редактирование коллекции и вишлиста](collection.md) · [Развёртывание на Linux-сервере](deployment.md) · [Перенос бакета S3](storage.md) · [Резервное копирование и восстановление](backups.md)
- [Локальный Compose](../../deploy/local/docker-compose.yml) и [серверный Compose](../../deploy/prod/docker-compose.yml). Серверный стек читает секреты из файлов и хранит данные на указанном диске.
- [Vue и nginx](../../apps/web), [Бэкенд Go, CLI и миграции](../../apps/backend), [контракт gRPC-Web](../../proto).

## Как помочь проекту

Для ошибки или правки справочника откройте [issue](https://github.com/dmamontov/periodic-table/issues). Укажите элемент, шаги воспроизведения и источник, если предлагаете исправить данные. Перед pull request запустите `make check`. Замеры, секреты и дампы базы храните за пределами Git.

## Данные и лицензия

Справочные свойства, обозначения опасности, фотографии и данные о производстве взяты из открытых источников, включая PubChem, Wikipedia и USGS Mineral Commodity Summaries. Для карт используется [@svg-maps/world](https://github.com/VictorCazanave/svg-maps) (CC BY 4.0). Гамма-спектры на демо измерил владелец коллекции.

Код распространяется по [лицензии MIT](../../LICENSE). У справочных данных и изображений могут быть собственные условия использования.
