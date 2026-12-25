# Сверка детальных листов
Обзор устарел. REF остаётся ссылкой API. В XML Dispatch 15 линий, часть без привязки концов. Связи восстановлены по 17 меткам FK. SQL оригинала нет. Для двух статусных типов предложены домены TEXT без ограничения значений до согласования справочника.

Лист | Таблица | Поля оригинала | Миграция
---|---|---|---
dispatch_db|branches|- `PK NN id : UUID`<br>- `NN name : VARCHAR(150)`<br>- `NN address : TEXT`<br>- `NN latitude : DOUBLE PRECISION`<br>- `NN longitude : DOUBLE PRECISION`<br>- `NN timezone : VARCHAR(100)`<br>- `NN is_active : BOOLEAN`|[001](../microservices/dispatch/migrations/001.sql)
dispatch_db|couriers|- `PK NN id : UUID`<br>- `FK NN branch_id : UUID`<br>- `NN full_name : VARCHAR(200)`<br>- `NN phone : VARCHAR(32)`<br>- `NN is_active : BOOLEAN`<br>- `NN created_at : TIMESTAMPTZ`|[001](../microservices/dispatch/migrations/001.sql)
dispatch_db|courier_shifts|- `PK NN id : UUID`<br>- `FK NN courier_id : UUID`<br>- `FK NN branch_id : UUID`<br>- `NN start_at : TIMESTAMPTZ`<br>- `NN end_at : TIMESTAMPTZ`<br>- `NN preparation_minutes : INTEGER`<br>- `actual_start_at : TIMESTAMPTZ`<br>- `actual_end_at : TIMESTAMPTZ`<br>- `NN status : shift_status`|[001](../microservices/dispatch/migrations/001.sql)
dispatch_db|skills|- `PK NN id : UUID`<br>- `UQ NN name : VARCHAR(150)`<br>- `description : TEXT`|[001](../microservices/dispatch/migrations/001.sql)
dispatch_db|courier_skills|- `PK FK NN courier_id : UUID`<br>- `PK FK NN skill_id : UUID`|[001](../microservices/dispatch/migrations/001.sql)
dispatch_db|services|- `PK NN id : UUID`<br>- `UQ NN name : VARCHAR(150)`<br>- `description : TEXT`<br>- `NN duration_minutes : INTEGER`<br>- `NN is_active : BOOLEAN`|[001](../microservices/dispatch/migrations/001.sql)
dispatch_db|service_required_skills|- `PK FK NN service_id : UUID`<br>- `PK FK NN skill_id : UUID`|[001](../microservices/dispatch/migrations/001.sql)
dispatch_db|equipment|- `PK NN id : UUID`<br>- `UQ NN name : VARCHAR(150)`<br>- `description : TEXT`<br>- `NN is_consumable : BOOLEAN`|[001](../microservices/dispatch/migrations/001.sql)
dispatch_db|service_equipment|- `PK FK NN service_id : UUID`<br>- `PK FK NN equipment_id : UUID`<br>- `NN quantity : INTEGER`|[001](../microservices/dispatch/migrations/001.sql)
dispatch_db|shift_equipment|- `PK FK NN shift_id : UUID`<br>- `PK FK NN equipment_id : UUID`<br>- `NN reserved_quantity : INTEGER`<br>- `NN issued_quantity : INTEGER`<br>- `NN used_quantity : INTEGER`<br>- `NN returned_quantity : INTEGER`|[001](../microservices/dispatch/migrations/001.sql)
dispatch_db|orders|- `PK NN id : UUID`<br>- `FK NN service_id : UUID`<br>- `NN client_name : VARCHAR(200)`<br>- `NN client_phone : VARCHAR(32)`<br>- `comment : TEXT`<br>- `NN time_window_start : TIMESTAMPTZ`<br>- `NN time_window_end : TIMESTAMPTZ`<br>- `NN duration_minutes : INTEGER`<br>- `NN status : order_status`<br>- `NN created_at : TIMESTAMPTZ`<br>- `NN updated_at : TIMESTAMPTZ`|[001](../microservices/dispatch/migrations/001.sql)
dispatch_db|order_addresses|- `PK FK NN order_id : UUID`<br>- `NN address : TEXT`<br>- `entrance : INTEGER`<br>- `apartment : INTEGER`<br>- `floor : SMALLINT`<br>- `NN latitude : DOUBLE PRECISION`<br>- `NN longitude : DOUBLE PRECISION`|[001](../microservices/dispatch/migrations/001.sql)
dispatch_db|order_status_history|- `PK NN id : BIGINT`<br>- `FK NN order_id : UUID`<br>- `old_status : order_status`<br>- `NN new_status : order_status`<br>- `REF changed_by : UUID`<br>- `NN changed_at : TIMESTAMPTZ`|[001](../microservices/dispatch/migrations/001.sql)
dispatch_db|courier_plans|- `PK NN id : UUID`<br>- `FK UQ NN shift_id : UUID`<br>- `NN version : INTEGER`<br>- `NN created_at : TIMESTAMPTZ`<br>- `NN updated_at : TIMESTAMPTZ`|[001](../microservices/dispatch/migrations/001.sql)
dispatch_db|plan_items|- `PK NN id : UUID`<br>- `FK NN plan_id : UUID`<br>- `FK UQ NN order_id : UUID`<br>- `NN sequence : INTEGER`<br>- `NN planned_start_at : TIMESTAMPTZ`<br>- `NN planned_end_at : TIMESTAMPTZ`<br>- `NN travel_seconds : INTEGER`|[001](../microservices/dispatch/migrations/001.sql)
geo_db|geocode_cache|- `PK NN id : UUID`<br>- `NN normalized_address : TEXT`<br>- `NN provider : VARCHAR(50)`<br>- `NN latitude : DOUBLE PRECISION`<br>- `NN longitude : DOUBLE PRECISION`<br>- `NN created_at : TIMESTAMPTZ`<br>- `NN expires_at : TIMESTAMPTZ`|[001](../microservices/geo/migrations/001.sql)
geo_db|travel_time_cache|- `PK NN id : UUID`<br>- `NN origin_cell_id : VARCHAR(32)`<br>- `NN destination_cell_id : VARCHAR(32)`<br>- `NN departure_time_bucket : TIME`<br>- `NN day_of_week : SMALLINT`<br>- `NN timezone : VARCHAR(100)`<br>- `NN transport_mode : VARCHAR(30)`<br>- `NN provider : VARCHAR(50)`<br>- `NN duration_seconds : INTEGER`<br>- `NN distance_meters : INTEGER`<br>- `NN created_at : TIMESTAMPTZ`<br>- `NN expires_at : TIMESTAMPTZ`|[001](../microservices/geo/migrations/001.sql)
tracking_db|courier_locations|- `PK REF NN courier_id : UUID`<br>- `REF NN shift_id : UUID`<br>- `NN latitude : DOUBLE PRECISION`<br>- `NN longitude : DOUBLE PRECISION`<br>- `accuracy_meters : REAL`<br>- `NN recorded_at : TIMESTAMPTZ`<br>- `NN received_at : TIMESTAMPTZ`|[001](../microservices/tracking/migrations/001.sql)
tracking_db|courier_location_history|- `PK NN id : BIGINT`<br>- `REF NN courier_id : UUID`<br>- `REF NN shift_id : UUID`<br>- `NN latitude : DOUBLE PRECISION`<br>- `NN longitude : DOUBLE PRECISION`<br>- `accuracy_meters : REAL`<br>- `NN recorded_at : TIMESTAMPTZ`<br>- `NN received_at : TIMESTAMPTZ`|[001](../microservices/tracking/migrations/001.sql)
tracking_db|tracking_sessions|- `PK NN id : UUID`<br>- `REF NN order_id : UUID`<br>- `REF NN courier_id : UUID`<br>- `REF NN shift_id : UUID`<br>- `NN started_at : TIMESTAMPTZ`<br>- `ended_at : TIMESTAMPTZ`|[001](../microservices/tracking/migrations/001.sql)
tracking_db|tracking_access_tokens|- `PK NN id : UUID`<br>- `REF NN order_id : UUID`<br>- `UQ NN token_hash : TEXT`<br>- `NN created_at : TIMESTAMPTZ`<br>- `NN expires_at : TIMESTAMPTZ`<br>- `revoked_at : TIMESTAMPTZ`|[001](../microservices/tracking/migrations/001.sql)
tracking_db|processed_events|- `PK NN event_id : UUID`<br>- `NN processed_at : TIMESTAMPTZ`|[001](../microservices/tracking/migrations/001.sql)

## ИСР 3.1 • ADR 002. Остатки смены

Предложение по §6.3 задания. В [миграции 002](../microservices/dispatch/migrations/002.sql) добавлено только поле shift_equipment.planned_quantity. До выезда NULL означает неизвестный комплект и исключает позицию из подбора. Не заполняем его по резерву или выдаче. Для действующей смены берём выдачу за вычетом расхода и возврата. Резерв расходников вычитается один раз, для последовательных визитов многоразовый инструмент нужен в максимальном количестве на один визит. При нехватке под существующий резерв новые назначения блокируются. Пополнение после старта запрещено.

Миграция проверяет количества и длительности в одной транзакции. При нарушении исправить исходные данные после сверки, повторить запуск. Номер схемы сохраняется в комментарии public. Проверка правил — go test ./microservices/dispatch/internal/models.

## ИСР 3.2 • ADR 003

[Изменения orders, plan_items и истории](../microservices/dispatch/migrations/003.sql) обеспечивают безопасный повтор и перенумерацию при вставке. Поля ключа и SHA-256 запроса допускают NULL для исторических записей. Существующие дубли позиций требуют ручной сверки до применения. См. [проверки](booking.log).

## ИСР 3.3 • ADR 004

[Миграция 004](../microservices/dispatch/migrations/004.sql) добавляет доступность смены available_after и прогноз окончания работы forecast_end. Оба поля допускают NULL. Изменение прогноза не меняет orders.time_window_start и orders.time_window_end. Для отмены используется существующая история статусов.

## ИСР 3.3–3.5 • ADR 005

[Поля идентичности и истории](../microservices/dispatch/migrations/005.sql) добавлены в существующие таблицы. Историческое received_at оставлено неизвестным. Проверка — [статусы K4](status.md).

## ИСР 3.5, 4.1 и 4.4 • назначение и GPS

[Dispatch 006](../microservices/dispatch/migrations/006.sql) хранит признак ручного закрепления и UUID текущего назначения. [Tracking 002](../microservices/tracking/migrations/002.sql) связывает токен и сессию с этим UUID. Отпечаток processed_events различает повтор и подмену содержимого. История координат получила генератор идентификаторов и индекс для чтения последней точки смены. Межбазовых FK нет. Число таблиц не изменилось.

[Dispatch 007](../microservices/dispatch/migrations/007.sql) сохраняет исходную смену заказа и признак ручной коррекции, индексирует окна и историю. [Ограничения исторических данных](reports.md).

[Dispatch 008](../microservices/dispatch/migrations/008.sql) создаёт стартовые справочники однократно при миграции. Сохранены [идентификатор демонстрационного отделения и существующие связи](admin.md).
