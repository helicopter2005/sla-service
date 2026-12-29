package ru.sla.engineer

import android.content.Context
import android.content.Intent
import android.location.Location
import com.google.gson.Gson
import com.google.gson.JsonObject
import com.google.gson.JsonParser
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import okhttp3.OkHttpClient
import retrofit2.Response
import retrofit2.Retrofit
import retrofit2.converter.gson.GsonConverterFactory
import java.io.IOException
import java.time.Instant
import java.util.UUID
import java.util.concurrent.TimeUnit

class EngineerRepository(private val context: Context) {
    private val vault = Vault(context)
    private val gson = Gson()
    private val session = Session(context, vault)
    private val mutex = Mutex()
    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.Main.immediate)
    private val api by lazy {
        Retrofit.Builder().baseUrl(BuildConfig.API_BASE_URL)
            .client(OkHttpClient.Builder().followRedirects(false).followSslRedirects(false)
                .connectTimeout(12, TimeUnit.SECONDS).readTimeout(15, TimeUnit.SECONDS).build())
            .addConverterFactory(GsonConverterFactory.create()).build().create(EngineerApi::class.java)
    }
    private val _data = MutableStateFlow(vault.read("local")?.let { gson.fromJson(it, LocalData::class.java) } ?: LocalData())
    val data = _data.asStateFlow()
    private val _signedIn = MutableStateFlow(session.hasAccount)
    val signedIn = _signedIn.asStateFlow()
    private val _busy = MutableStateFlow(false)
    val busy = _busy.asStateFlow()
    private val _tracking = MutableStateFlow(false)
    val tracking = _tracking.asStateFlow()
    val configured get() = session.configured
    private var lastRefreshAttempt = 0L

    init {
        if (_signedIn.value && _data.value.queue.isNotEmpty() && !_data.value.blocked) QueueWorker.schedule(context)
        scope.launch {
            while (true) {
                if (_signedIn.value && configured) sync(false)
                delay(3_000)
            }
        }
    }

    private fun save(value: LocalData) {
        vault.write("local", gson.toJson(value))
        _data.value = value
    }

    fun loginIntent() = session.loginIntent()

    suspend fun login(intent: Intent): Boolean = mutex.withLock {
        _busy.value = true
        try {
            session.acceptLogin(intent)
            _signedIn.value = true
            save(_data.value.copy(refreshRequired = true, blocked = false, message = null))
            if (_data.value.queue.isNotEmpty()) QueueWorker.schedule(context)
            true
        } catch (_: Exception) {
            false
        } finally {
            _busy.value = false
        }
    }

    suspend fun logout() = mutex.withLock {
        session.clear()
        _data.value = LocalData()
        _signedIn.value = false
        _tracking.value = false
        QueueWorker.cancel(context)
    }

    fun setTracking(running: Boolean) { _tracking.value = running }

    suspend fun roads(): JsonObject? = withContext(Dispatchers.IO) {
        if (!configured) return@withContext null
        try {
            val response = api.roads()
            if (!response.isSuccessful) {
                response.errorBody()?.close()
                return@withContext null
            }
            response.body()?.use { body ->
                val source = body.source()
                source.request(32L * 1024 * 1024 + 1)
                if (source.buffer.size > 32L * 1024 * 1024) return@use null
                val json = JsonParser.parseString(source.readUtf8()).asJsonObject
                if (json.get("type")?.asString == "FeatureCollection" && json.get("features")?.isJsonArray == true) json else null
            }
        } catch (error: Exception) {
            if (error is CancellationException) throw error
            null
        }
    }

    suspend fun route(query: RouteQuery): RoutePreview? {
        if (!_signedIn.value || !configured) return null
        return try {
            val response = api.route(query)
            if (!response.isSuccessful) {
                response.errorBody()?.close()
                return null
            }
            val path = response.body()?.routes?.firstOrNull() ?: return null
            if (!path.distance.isFinite() || !path.duration.isFinite() || path.distance < 0 || path.duration < 0 ||
                path.geometry.type != "LineString" || path.geometry.coordinates.size < 2 ||
                path.geometry.coordinates.any { it.routePoint() == null }) return null
            RoutePreview(path, response.headers()["X-Mock"] == "true")
        } catch (error: Exception) {
            if (error is CancellationException) throw error
            null
        }
    }

    // Callers run on the main dispatcher. Saving locally must not wait for an in-flight HTTP request.
    fun enqueueVisit(shiftId: String, visitId: String, expectedStatus: String): Boolean {
        val local = _data.value
        if (!_signedIn.value || local.blocked || local.refreshRequired) return false
        val projection = local.projection()
        if (shiftId in projection.blockedShifts) return false
        val shift = projection.plan?.shifts?.firstOrNull { it.shift == shiftId } ?: return false
        val visit = shift.orders.firstOrNull { it.order == visitId } ?: return false
        val event = createVisitEvent(shift, visit) ?: return false
        if (event.status != expectedStatus) return false
        save(local.copy(queue = local.queue + QueuedEvent(visit = event)))
        QueueWorker.schedule(context)
        return true
    }

    fun enqueueLocation(shiftId: String, location: Location): Boolean {
        val local = _data.value
        val now = System.currentTimeMillis()
        if (!_signedIn.value || local.trackingShift() != shiftId || location.time > now || now - location.time > 120_000) return false
        val event = LocationEvent(UUID.randomUUID().toString(), shiftId, Instant.ofEpochMilli(location.time).toString(),
            location.latitude, location.longitude, if (location.hasAccuracy()) location.accuracy else null)
        save(local.copy(queue = local.queue + QueuedEvent(location = event)))
        QueueWorker.schedule(context)
        return true
    }

    fun acknowledgeRejected(reviewed: List<RejectedEvent>) {
        val local = _data.value
        if (local.refreshRequired || local.blocked) return
        save(local.copy(rejected = local.rejected.filterNot { it in reviewed }, message = if (local.queue.isEmpty()) null else local.message))
    }

    suspend fun sync(manual: Boolean) = mutex.withLock {
        if (!_signedIn.value || !configured) return
        val now = System.currentTimeMillis()
        if (manual && _data.value.blocked) {
            save(_data.value.copy(blocked = false, message = null))
            if (_data.value.queue.isNotEmpty()) QueueWorker.schedule(context)
        }
        if (_data.value.blocked) return
        val due = _data.value.queue.firstOrNull()?.let { it.retryAt <= now } == true
        val refresh = manual || now - lastRefreshAttempt >= 60_000 ||
            ((_data.value.refreshRequired || _data.value.refreshPending) && now - lastRefreshAttempt >= 10_000)
        if (!due && !refresh) return
        _busy.value = true
        try {
            while (true) {
                val head = _data.value.queue.firstOrNull() ?: break
                if (head.retryAt > System.currentTimeMillis()) break
                if (!deliver(head)) break
            }
            if (!_data.value.blocked && (refresh || _data.value.refreshRequired || _data.value.refreshPending)) refreshPlan()
        } finally {
            _busy.value = false
        }
    }

    private suspend fun <T> authorized(request: suspend (String) -> Response<T>): Response<T> {
        val response = request("Bearer ${session.token()}")
        if (response.code() != 401) return response
        response.errorBody()?.close()
        return request("Bearer ${session.token(forceRefresh = true)}")
    }

    private suspend fun fetchPlan(): Plan {
        lastRefreshAttempt = System.currentTimeMillis()
        val response = authorized { api.plan(it) }
        if (!response.isSuccessful) {
            response.errorBody()?.close()
            throw ApiFailure(response.code())
        }
        return response.body() ?: throw IOException("Empty plan")
    }

    private suspend fun refreshPlan() {
        try {
            val plan = fetchPlan()
            val local = _data.value
            save(local.copy(plan = plan, refreshedAt = System.currentTimeMillis(), refreshRequired = false, refreshPending = false,
                message = if (local.queue.isEmpty() && local.message == OFFLINE) null else local.message))
        } catch (error: Exception) {
            if (error is CancellationException) throw error
            showFailure(error)
        }
    }

    private suspend fun deliver(head: QueuedEvent): Boolean {
        try {
            val response = authorized { token ->
                head.visit?.let { api.status(token, it) } ?: api.gps(token, requireNotNull(head.location))
            }
            if (response.isSuccessful && response.body()?.let { it.accepted || it.duplicate } == true) {
                val local = _data.value
                val accepted = local.acceptHead()
                save(accepted.copy(message = if (local.message == OFFLINE && accepted.queue.isEmpty()) null else local.message))
                return true
            }
            response.errorBody()?.close()
            when (response.code()) {
                409 -> return reconcile(head)
                400 -> rejectHead("Сервер отклонил событие. Сверьте сохранённые действия с планом и диспетчером.")
                401, 403 -> throw ApiFailure(response.code())
                429 -> retry(head, response.headers()["Retry-After"]?.toLongOrNull())
                else -> retry(head)
            }
        } catch (error: Exception) {
            if (error is CancellationException) throw error
            if (error is SignInRequired || error is ApiFailure && error.code in listOf(401, 403)) showFailure(error)
            else retry(head)
        }
        return false
    }

    private suspend fun reconcile(head: QueuedEvent): Boolean {
        val plan = fetchPlan()
        val local = _data.value
        val event = head.visit
        val actual = plan.shifts.firstOrNull { it.shift == head.shift }?.orders?.firstOrNull { it.order == event?.order }
        val accepted = event != null && actual != null && alreadyReached(actual.status, event.status)
        val reconciled = if (accepted) local.copy(queue = local.queue.drop(1)) else local.rejectHead(
            if (event != null) "План изменился. Сверьте сохранённые действия с диспетчером." else "Координата отклонена сервером."
        )
        save(reconciled.copy(plan = plan, refreshedAt = System.currentTimeMillis(),
            refreshRequired = false, refreshPending = false,
            message = if (local.message == OFFLINE && reconciled.queue.isEmpty()) null else local.message))
        return true
    }

    private fun rejectHead(message: String) {
        val local = _data.value
        save(local.rejectHead(message).copy(refreshRequired = true, refreshPending = true))
    }

    private fun retry(head: QueuedEvent, retryAfter: Long? = null) {
        val local = _data.value
        val waitSeconds = maxOf(5L * (1L shl head.attempts.coerceIn(0, 6)), retryAfter ?: 0L).coerceAtMost(3600L)
        val updated = head.copy(attempts = head.attempts + 1, retryAt = System.currentTimeMillis() + waitSeconds * 1000)
        save(local.copy(queue = listOf(updated) + local.queue.drop(1), message = OFFLINE))
    }

    private fun showFailure(error: Exception) {
        val local = _data.value
        val message = when {
            error is SignInRequired || error is ApiFailure && error.code == 401 -> "Сеанс истёк. Обновите данные или войдите снова."
            error is ApiFailure && error.code == 403 -> "Доступ закрыт. Проверьте роль и назначение у диспетчера."
            else -> OFFLINE
        }
        save(local.copy(message = message, blocked = message != OFFLINE))
    }

    private class ApiFailure(val code: Int) : Exception()
    companion object { private const val OFFLINE = "Нет связи с сервером. События сохранены, отправка повторится автоматически." }
}
