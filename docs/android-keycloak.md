# Подключение Android

Мобильный клиент находится в [android/](../android/), инструкции по сборке APK и установке — в [README Android](../android/README.md). Серверный контракт K4/K5 доступен в [OpenAPI](../contracts/openapi/v1/sla.json). Исполняемый пример входа и чтения плана находится в [tests/android_auth.py](../tests/android_auth.py). Для симуляции событий см. [сценарии статусов](status.md) и [GPS](tracking.md).

## Настройка отладки

1. Запустите городской профиль. В админке свяжите инженера с пользователем Keycloak с ролью engineer. Без связи план пуст. Диспетчер создаёт смену, назначает визит и выдаёт комплект.
2. При подключении по USB выполните в PowerShell `8100,8105 | ForEach-Object { adb reverse tcp:$_ tcp:$_ }`. В отладочном варианте приложения разрешите HTTP только для 127.0.0.1. Для релиза используйте доверенный HTTPS и соответствующий issuer.
3. Подключите AppAuth через системный браузер. Issuer — `http://127.0.0.1:8105/realms/sla`, clientId — `sla-android`, redirectUri — `ru.sla.engineer:/callback`. Для AppAuth задайте manifestPlaceholder appAuthRedirectScheme равным ru.sla.engineer. Используйте Authorization Code + PKCE S256 со scope openid и проверкой state. Секрет серверного клиента не нужен. Сохраняйте AuthState в зашифрованном хранилище, обновляйте токен через performActionWithFreshTokens.
4. Все запросы идут через `http://127.0.0.1:8100/v1/`. Отправляйте POST, Content-Type application/json, Authorization Bearer с access token. Не используйте ID token. Не записывайте заголовки и координаты в диагностические логи.

## Минимальный интерфейс Retrofit

```kotlin
interface EngineerApi {
    @POST("plan") suspend fun plan(@Body query: Map<String,String> = emptyMap()): Plan
    @POST("status") suspend fun status(@Body event: VisitEvent): Ack
    @POST("gps") suspend fun gps(@Body event: LocationEvent): Ack
}
```

DTO и примеры JSON берите из операций plan, status и gps. Заголовок Bearer добавляйте только для своего сервера.

- plan получает объект {}. У смены есть shift, version и orders. Координаты point следуют в порядке долгота, широта. Показывайте время Тюмени. Пустой массив shifts допустим.
- Встроенная карта Android использует дорожный GeoJSON `/roads.json` шлюза SLA, маршрут `POST /v1/route` от Geo/OSRM и координаты из `plan`. Для городского дорожного слоя требуется запущенный городской профиль. MapLibre отображает маркеры визитов, отделение, выбранный маршрут и локальную GPS-позицию.
- Для status передавайте eventId (новый UUID события), shift, order, version из плана, status и recordedAt с часовым поясом RFC3339. Переходы идут от confirmed через en_route, arrived, in_progress к completed. Обновляйте план после изменений.
- Для gps передавайте eventId, shift, recordedAt, latitude, longitude и при наличии accuracyMeters. Прекращайте отслеживание при завершении работы. Диспетчер получает координаты только для активной поездки. Метки старше двух минут скрыты.
- При таймауте или 503 повторяйте неизменённое событие с прежним UUID с возрастающими интервалами. Сохраняйте порядок событий. Клиент отображает локально сохранённые переходы и может записать последующие статусы и GPS без связи, сохраняя исходную версию плана. duplicate означает успешную повторную доставку. При 409 перечитайте план и сверяйте уже принятый статус. Отклонённые события и зависимые записи той же смены сохраняются для сверки с диспетчером. Изменённое событие требует нового UUID. При 401 обновите токен один раз, при 403 проверьте роль и назначение. При 429 отложите запрос.

## Проверка

На ПК с Chrome и Python Playwright выполните `python tests/android_auth.py`. Тест получает код из ответа Keycloak, обменивает с PKCE и читает план. Он не проверяет intent-фильтр, разрешения GPS и фоновый режим устройства. Их проверяет команда приложения на устройстве.
