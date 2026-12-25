# SLA Service • Текстовая выгрузка схем БД

Выгрузка подписей ячеек из активных листов HTML draw.io. Сверяй связи, линии и кардинальности с оригиналами. Выгрузка не содержит DDL. Нумерацию и названия из обзорной схемы сверяй с детальными листами и планом.

## схема_БД.drawio(1).html

- Схема баз данных · Courier Dispatch
- PostgreSQL 14+ / 3 независимые БД / 28 таблиц
- Web · клиент / администратор
- Android · курьер
- dispatch-service dispatch_db · 21 таблица Заявки, смены, планы, оборудование
- geo-service geo_db · 2 таблицы Кэш адресов и времени в пути
- tracking-service tracking_db · 5 таблиц Координаты, сессии, токены
- MapLibre GL JS · отображение карты в браузере клиента
- Заявки / администрирование
- Смены / статусы
- GPS
- StartTracking / StopTracking
- Адреса / время в пути
- Координаты по заявке
- Между базами нет физических FOREIGN KEY. Идентификаторы заявки, смены и курьера передаются через API / события.

## dispatch_db.drawio(1).html

dispatch_db  
PK — первичный ключ · FK — внешний ключ · UQ — UNIQUE · NN — NOT NULL · REF — логическая ссылка на auth_db.users.id  
15 таблиц · 17 внешних ключей · по обновлённому dispatch_db.sql


### `branches`

- `PK NN id : UUID`
- `NN name : VARCHAR(150)`
- `NN address : TEXT`
- `NN latitude : DOUBLE PRECISION`
- `NN longitude : DOUBLE PRECISION`
- `NN timezone : VARCHAR(100)`
- `NN is_active : BOOLEAN`

### `couriers`

- `PK NN id : UUID`
- `FK NN branch_id : UUID`
- `NN full_name : VARCHAR(200)`
- `NN phone : VARCHAR(32)`
- `NN is_active : BOOLEAN`
- `NN created_at : TIMESTAMPTZ`

### `courier_shifts`

- `PK NN id : UUID`
- `FK NN courier_id : UUID`
- `FK NN branch_id : UUID`
- `NN start_at : TIMESTAMPTZ`
- `NN end_at : TIMESTAMPTZ`
- `NN preparation_minutes : INTEGER`
- `actual_start_at : TIMESTAMPTZ`
- `actual_end_at : TIMESTAMPTZ`
- `NN status : shift_status`

### `skills`

- `PK NN id : UUID`
- `UQ NN name : VARCHAR(150)`
- `description : TEXT`

### `courier_skills`

- `PK FK NN courier_id : UUID`
- `PK FK NN skill_id : UUID`

### `services`

- `PK NN id : UUID`
- `UQ NN name : VARCHAR(150)`
- `description : TEXT`
- `NN duration_minutes : INTEGER`
- `NN is_active : BOOLEAN`

### `service_required_skills`

- `PK FK NN service_id : UUID`
- `PK FK NN skill_id : UUID`

### `equipment`

- `PK NN id : UUID`
- `UQ NN name : VARCHAR(150)`
- `description : TEXT`
- `NN is_consumable : BOOLEAN`

### `service_equipment`

- `PK FK NN service_id : UUID`
- `PK FK NN equipment_id : UUID`
- `NN quantity : INTEGER`

### `shift_equipment`

- `PK FK NN shift_id : UUID`
- `PK FK NN equipment_id : UUID`
- `NN reserved_quantity : INTEGER`
- `NN issued_quantity : INTEGER`
- `NN used_quantity : INTEGER`
- `NN returned_quantity : INTEGER`

### `orders`

- `PK NN id : UUID`
- `FK NN service_id : UUID`
- `NN client_name : VARCHAR(200)`
- `NN client_phone : VARCHAR(32)`
- `comment : TEXT`
- `NN time_window_start : TIMESTAMPTZ`
- `NN time_window_end : TIMESTAMPTZ`
- `NN duration_minutes : INTEGER`
- `NN status : order_status`
- `NN created_at : TIMESTAMPTZ`
- `NN updated_at : TIMESTAMPTZ`

### `order_addresses`

- `PK FK NN order_id : UUID`
- `NN address : TEXT`
- `entrance : INTEGER`
- `apartment : INTEGER`
- `floor : SMALLINT`
- `NN latitude : DOUBLE PRECISION`
- `NN longitude : DOUBLE PRECISION`

### `order_status_history`

- `PK NN id : BIGINT`
- `FK NN order_id : UUID`
- `old_status : order_status`
- `NN new_status : order_status`
- `REF changed_by : UUID`
- `NN changed_at : TIMESTAMPTZ`

### `courier_plans`

- `PK NN id : UUID`
- `FK UQ NN shift_id : UUID`
- `NN version : INTEGER`
- `NN created_at : TIMESTAMPTZ`
- `NN updated_at : TIMESTAMPTZ`

### `plan_items`

- `PK NN id : UUID`
- `FK NN plan_id : UUID`
- `FK UQ NN order_id : UUID`
- `NN sequence : INTEGER`
- `NN planned_start_at : TIMESTAMPTZ`
- `NN planned_end_at : TIMESTAMPTZ`
- `NN travel_seconds : INTEGER`

Линии — физические FK. REF — ссылка на auth_db без физического FK. CHECK, DEFAULT, индексы, ENUM, триггеры и EXCLUDE определены в SQL-скрипте.

## geo_db.drawio(1).html

geo_db  
PK — первичный ключ · FK — внешний ключ · UQ — UNIQUE поля · NN — NOT NULL · REF — логическая ссылка на dispatch_db  
2 таблиц · поля и типы из SQL · составные ключи: несколько строк PK


### `geocode_cache`

- `PK NN id : UUID`
- `NN normalized_address : TEXT`
- `NN provider : VARCHAR(50)`
- `NN latitude : DOUBLE PRECISION`
- `NN longitude : DOUBLE PRECISION`
- `NN created_at : TIMESTAMPTZ`
- `NN expires_at : TIMESTAMPTZ`

### `travel_time_cache`

- `PK NN id : UUID`
- `NN origin_cell_id : VARCHAR(32)`
- `NN destination_cell_id : VARCHAR(32)`
- `NN departure_time_bucket : TIME`
- `NN day_of_week : SMALLINT`
- `NN timezone : VARCHAR(100)`
- `NN transport_mode : VARCHAR(30)`
- `NN provider : VARCHAR(50)`
- `NN duration_seconds : INTEGER`
- `NN distance_meters : INTEGER`
- `NN created_at : TIMESTAMPTZ`
- `NN expires_at : TIMESTAMPTZ`

Независимые таблицы кэша: физических FK нет. Составные UNIQUE и сроки хранения определены в SQL.

## track_db.drawio(1).html

tracking_db  
PK — первичный ключ · FK — внешний ключ · UQ — UNIQUE поля · NN — NOT NULL · REF — логическая ссылка на dispatch_db  
5 таблиц · поля и типы из SQL · составные ключи: несколько строк PK


### `courier_locations`

- `PK REF NN courier_id : UUID`
- `REF NN shift_id : UUID`
- `NN latitude : DOUBLE PRECISION`
- `NN longitude : DOUBLE PRECISION`
- `accuracy_meters : REAL`
- `NN recorded_at : TIMESTAMPTZ`
- `NN received_at : TIMESTAMPTZ`

### `courier_location_history`

- `PK NN id : BIGINT`
- `REF NN courier_id : UUID`
- `REF NN shift_id : UUID`
- `NN latitude : DOUBLE PRECISION`
- `NN longitude : DOUBLE PRECISION`
- `accuracy_meters : REAL`
- `NN recorded_at : TIMESTAMPTZ`
- `NN received_at : TIMESTAMPTZ`

### `tracking_sessions`

- `PK NN id : UUID`
- `REF NN order_id : UUID`
- `REF NN courier_id : UUID`
- `REF NN shift_id : UUID`
- `NN started_at : TIMESTAMPTZ`
- `ended_at : TIMESTAMPTZ`

### `tracking_access_tokens`

- `PK NN id : UUID`
- `REF NN order_id : UUID`
- `UQ NN token_hash : TEXT`
- `NN created_at : TIMESTAMPTZ`
- `NN expires_at : TIMESTAMPTZ`
- `revoked_at : TIMESTAMPTZ`

### `processed_events`

- `PK NN event_id : UUID`
- `NN processed_at : TIMESTAMPTZ`

Физических FK нет. REF: courier_id → couriers.id; shift_id → courier_shifts.id; order_id → orders.id (dispatch_db).
