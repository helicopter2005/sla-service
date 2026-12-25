# Dispatch • Справочники

POST /v1/catalog выдаёт открытый список активных отделений и услуг. POST /v1/resources требует Basic admin и дополнительно показывает инженеров, смены, навыки, оборудование и связи. POST /v1/create создаёт одну запись с зависимостями в одной транзакции и возвращает id. Повтор создаёт новую запись либо конфликтует с ограничением уникальности. Редактирование и удаление пока недоступны.

| kind | Поля |
|---|---|
| branch | name, address, latitude, longitude. Зона Asia/Yekaterinburg |
| skill | name |
| equipment | name, consumable |
| service | name, minutes, skills (UUID[]), equipment (UUID → количество) |
| engineer | name, branch, skills |
| shift | branch, engineer, start, end (RFC3339), minutes на подготовку, equipment (план) |

Смена создаётся с блокировкой строки инженера. Пересечение интервалов возвращает 409. Неверные связи и количества дают 400. Время подготовки должно оставлять доступное время выезда.
