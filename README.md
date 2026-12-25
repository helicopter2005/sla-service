# SLA Service • Тюмень

Локальный стенд для разработки API планирования выездов. Первый проход S1 и проверка маршрутизации S2. При старте в проекте были только исходники в [папке задания](промпт/). Формального старта и приёмки нет.

**Не использовать для реальных заявок.** Бронь, окна, план, статусы, GPS, GLPI и геокодирование возвращают примеры. Позиция закрыта. Веб-интерфейс и алгоритм планирования ещё не реализованы.

## Запуск в PowerShell

Проверено с Go 1.27.1, Python 3.13 и Docker Desktop с Linux-контейнерами. Все команды из корня. Генератор .env запускается один раз на чистой копии. В текущей рабочей папке файл уже есть.

~~~powershell
if (!(Test-Path .env)) { python tests/env.py }
./build.ps1
docker compose run --rm --no-deps --env-from-file .env auth seed
docker compose ps
8101..8104 | ForEach-Object { Invoke-RestMethod "http://127.0.0.1:$_/ready" }
go test ./...
python tests/check.py
python tools/engineer-simulator/run.py
~~~

Проверка временно отключает тестового инженера. Запускать только на выделенном тестовом стенде. Сборка создаёт Linux-бинарники в bin. Перед пересборкой остановить сервисы. После неё при изменении кода выполнить docker compose restart.

~~~powershell
docker compose stop
docker compose up -d --wait
~~~

## Для МД

Черновик [OpenAPI](contracts/openapi/v1/sla.json) содержит примеры JSON. На ПК используйте 127.0.0.1. Для Android по USB выполните adb reverse tcp:8101 tcp:8101 и повторите для 8103, 8104. Только для изолированных тестов используйте HTTP Basic, логин engineer и TEST_PASSWORD из локального .env. Не включайте пароль в сборку. Симулятор вызывает POST /v1/plan, /v1/status, /v1/gps. Заголовок X-Mock обозначает фикстуру. Нет сохранения, проверки назначения, дедупликации и синхронизации очереди.

## Изолированная проверка FreeIPA и OSRM

Открыть отдельную PowerShell после сборки. Профиль проверяет отсутствие локального входа. Корпоративный адаптер ещё не подключён, ожидается 503. Команда prepare нужна один раз для синтетического графа.

~~~powershell
$env:COMPOSE_PROJECT_NAME='slaipa'
$env:PORT_PREFIX='82'
$env:AUTH_PROVIDER='freeipa'
$env:MOCK='false'
$env:APP_ENV='production'
$env:GRAPH='synthetic'
python tests/roads.py prepare
docker compose --profile roads up -d --wait
python tests/check.py
python tests/roads.py
docker compose --profile roads stop
~~~

## Документация

- [11 артефактов и стандарты](docs/evidence.md) · [ИСР, US, EP и проверки](docs/traceability.md)
- [Дорожная карта](ROADMAP.md) · [риски](docs/risks.md) · [шаблоны и заявки](docs/templates.md)
- [Архитектура и решения](docs/architecture.md) · [сверка полей](docs/database.md)
- [Результаты локальной проверки](docs/local.log) · [профиль FreeIPA](docs/freeipa.log) · [OSRM](docs/roads.log)

GitLab CI требует выделенного одноразового Linux shell runner с Docker Compose, Python 3 и свободными портами. Реальный pipeline не запускался. Для проверки OpenAPI использован python -m openapi_spec_validator contracts/openapi/v1/sla.json. В CI настроен отдельный линтер.
