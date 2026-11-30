[English](../../README.md) · **Русский** · [简体中文](../zh/README.md)

# Периодическая таблица химических элементов

Периодическая таблица из 118 элементов с офлайн-режимом, коллекцией образцов и спектрами RadiaCode.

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

Откройте [localhost:3003](http://localhost:3003). Локальный стек загрузит справочник и создаст пустую коллекцию. Команда `make local-down` остановит сервисы и сохранит данные.

## Документация

[Локальная разработка](development.md) · [Тесты](testing.md) · [Коллекция](collection.md) · [Развёртывание](deployment.md) · [S3](storage.md) · [Резервные копии](backups.md)

## Как помочь проекту

Нашли ошибку? [Создайте issue](https://github.com/dmamontov/periodic-table/issues) с названием элемента и шагами воспроизведения или источником данных. Перед pull request запустите `make check`.

## Данные и лицензия

Справочные свойства, обозначения опасности, фотографии и данные о производстве взяты из открытых источников, включая PubChem, Wikipedia и USGS Mineral Commodity Summaries. Для карт используется [@svg-maps/world](https://github.com/VictorCazanave/svg-maps) (CC BY 4.0). Гамма-спектры на демо измерил владелец коллекции.

Код распространяется по [лицензии MIT](../../LICENSE). У справочных данных и изображений могут быть собственные условия использования.
