# SLA Service • Тюмень

[Swagger UI](http://127.0.0.1:8100/swagger/) · [Тестирование API](docs/swagger.md)

[Этапы 1–8 и ручная проверка](docs/handover.md) · [Keycloak](docs/sso.md) · [Android](docs/android-keycloak.md) · [Эксплуатация](docs/runtime.md)


Локальный стенд для разработки API планирования выездов. Справочники, бронирование и веб-интерфейсы S2–S5. При старте в проекте были только исходники в [папке задания](промпт/). Формального старта и приёмки нет.

**Не использовать для реальных заявок.** [Окна, OR-Tools и бронь](docs/booking.md) работают с PostgreSQL на городском графе или в учебном режиме. [План и статусы](docs/status.md) сохраняются в БД. [GPS и доступ по ссылке](docs/tracking.md) проверены на тестовых событиях. Для поиска домов и маршрутов Тюмени запустите `./city.ps1` после [подготовки городских данных](docs/city.md). При вводе адреса выберите дом из подсказок. [Протокол и готовность к приёмке](docs/acceptance.md).

[Вызов инженера](http://127.0.0.1:8100/) · [Администратор](http://127.0.0.1:8100/admin) · [Диспетчер](http://127.0.0.1:8100/dispatcher) · [Инструкции и тестовые данные](docs/web.md). Логины admin и dispatcher, пароль TEST_PASSWORD из локального .env. [Роли, стартовые данные и инструкции по сменам](docs/admin.md). При первой миграции создаются три отделения, четыре навыка и четыре позиции оборудования.

[Совместная оптимизация смен, задержки и отмены](docs/replanning.md) · [Протокол испытаний](docs/replan.log) · [Редактирование справочников](docs/booking.md)

## Запуск в PowerShell

Проверено с Go 1.27.1, Python 3.13 и Docker Desktop с Linux-контейнерами. Все команды из корня. Генератор .env запускается один раз на чистой копии. В текущей рабочей папке файл уже есть.

~~~powershell
if (!(Test-Path .env)) { python tests/env.py }
./build.ps1
docker compose run --rm --no-deps --env-from-file .env auth seed
python tools/demo.py
docker compose ps
8101..8104 | ForEach-Object { Invoke-RestMethod "http://127.0.0.1:$_/ready" }
go test ./...
python tests/check.py
python tests/resources.py
python tools/engineer-simulator/run.py
~~~

Проверка временно отключает тестового инженера. Запускать только на выделенном тестовом стенде. Сборка создаёт Linux-бинарники в bin. Перед пересборкой остановить сервисы. После неё при изменении кода выполнить docker compose restart.

~~~powershell
docker compose stop
docker compose up -d --wait
~~~

## Для МД

[Android и PKCE](docs/android-keycloak.md) · [OpenAPI](contracts/openapi/v1/sla.json) содержит примеры JSON. На ПК используйте 127.0.0.1. Для Android по USB выполните adb reverse tcp:8101 tcp:8101 и повторите для 8103, 8104. Только для изолированных тестов используйте HTTP Basic, логин engineer и TEST_PASSWORD из локального .env. Не включайте пароль в сборку. [Симулятор и переходы статусов](docs/status.md).

## Изолированная проверка OSRM

Открыть отдельную PowerShell после сборки. Команда prepare нужна один раз для синтетического графа.

~~~powershell
$env:COMPOSE_PROJECT_NAME='slaroads'
$env:PORT_PREFIX='82'
$env:MOCK='false'
$env:APP_ENV='test'
$env:GRAPH='synthetic'
python tests/roads.py prepare
docker compose --profile roads up -d --wait
python tests/roads.py
docker compose --profile roads stop
~~~

## Документация

- [11 артефактов и стандарты](docs/evidence.md) · [ИСР, US, EP и проверки](docs/traceability.md)
- [Дорожная карта](ROADMAP.md) · [риски](docs/risks.md) · [шаблоны](docs/templates.md)
- [Архитектура и решения](docs/architecture.md) · [сверка полей](docs/database.md)
- [Результаты локальной проверки](docs/local.log) · [OSRM](docs/roads.log)

GitLab CI требует выделенного одноразового Linux shell runner с Docker Compose, Python 3 и свободными портами. Реальный pipeline не запускался. Для проверки OpenAPI использован python -m openapi_spec_validator contracts/openapi/v1/sla.json. В CI настроен отдельный линтер.

## Ресурсы смены • ИСР 3.1

Как и бронь, эти операции работают с PostgreSQL даже при MOCK=true. Используйте только тестовый стенд. [Формат запросов](contracts/openapi/v1/sla.json) и [правила остатка](docs/database.md).

- Диспетчер вызывает POST /v1/candidates с UUID отделения, услуги и временем начала визита в RFC3339. Система проверяет активность, смену, подготовку, длительность, занятость, навыки и наличие комплекта. Ответ содержит версию плана. Это предварительный список без расчёта дороги.
- Диспетчер вызывает POST /v1/issue с UUID смены и полным набором количеств по UUID оборудования. Запрос запускает запланированную смену в её интервале. Нехватка относительно резерва, превышение плана, повтор или неполный комплект дают HTTP 409 без частичной выдачи. Перенос заявок при дефиците ещё не автоматизирован.
- python tests/resources.py создаёт временную смену, проверяет роли через API, отбор и конкуренцию выдачи, затем удаляет свои тестовые записи. [Результат](docs/resources.log). Отдельно tests/check.py проверяет запрет выдачи для инженера.



[Отчёт SLA и загрузка инженеров](docs/reports.md) доступны диспетчеру в расписании.

[US12 и проверка дневного объёма 30/120](docs/load.md) на локальном стенде.
