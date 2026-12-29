package ru.sla.engineer

import com.google.gson.annotations.SerializedName
import retrofit2.Response
import retrofit2.http.Body
import retrofit2.http.Header
import retrofit2.http.POST
import retrofit2.http.GET
import retrofit2.http.Streaming
import okhttp3.ResponseBody
import java.time.Instant
import java.time.LocalDate
import java.time.OffsetDateTime
import java.time.YearMonth
import java.time.ZoneId
import java.time.format.DateTimeFormatter
import java.util.Locale
import java.util.UUID

data class Plan(val shifts: List<Shift> = emptyList())
data class Shift(
    val shift: String, val version: Int, val status: String, val start: String, val end: String,
    val branch: String, val depot: List<Double>, val orders: List<Visit>
) {
    val currentVisit get() = orders.sortedBy { it.sequence }.firstOrNull { it.status != "completed" }
}

data class Visit(
    val order: String, val status: String, val address: String, val service: String,
    val point: List<Double>, val window: String, val end: String, val travelSeconds: Int,
    val sequence: Int, val details: VisitDetails?, val contact: String?, val name: String?
)

data class VisitDetails(
    @SerializedName(value = "Entrance", alternate = ["entrance"]) val entrance: String? = null,
    @SerializedName(value = "Floor", alternate = ["floor"]) val floor: String? = null,
    @SerializedName(value = "Apartment", alternate = ["apartment"]) val apartment: String? = null,
    @SerializedName(value = "Intercom", alternate = ["intercom"]) val intercom: String? = null,
    @SerializedName(value = "Note", alternate = ["note"]) val note: String? = null
) {
    fun description(): String = listOfNotNull(
        entrance?.takeIf { it.isNotBlank() }?.let { "Подъезд $it" },
        floor?.takeIf { it.isNotBlank() }?.let { "Этаж $it" },
        apartment?.takeIf { it.isNotBlank() }?.let { "Квартира $it" },
        intercom?.takeIf { it.isNotBlank() }?.let { "Домофон $it" },
        note?.takeIf { it.isNotBlank() }
    ).joinToString(" · ")
}

data class VisitEvent(
    val eventId: String, val shift: String, val order: String, val version: Int,
    val status: String, val recordedAt: String
)
data class LocationEvent(
    val eventId: String, val shift: String, val recordedAt: String, val latitude: Double,
    val longitude: Double, val accuracyMeters: Float?
)
data class Ack(val accepted: Boolean, val duplicate: Boolean)

data class RoutePoint(val latitude: Double, val longitude: Double)
data class RouteQuery(val points: List<RoutePoint>)
data class RouteGeometry(val type: String, val coordinates: List<List<Double>>)
data class RoutePath(val duration: Double, val distance: Double, val geometry: RouteGeometry)
data class RouteResponse(val routes: List<RoutePath>)
data class RoutePreview(val path: RoutePath, val mock: Boolean)

fun List<Double>.routePoint(): RoutePoint? = if (size == 2 && this[0] in -180.0..180.0 && this[1] in -90.0..90.0) {
    RoutePoint(this[1], this[0])
} else null

fun Shift.routeTo(visit: Visit): RouteQuery? {
    val previous = orders.filter { it.sequence < visit.sequence }.maxByOrNull { it.sequence }
    val origin = (previous?.point ?: depot).routePoint() ?: return null
    val destination = visit.point.routePoint() ?: return null
    return RouteQuery(listOf(origin, destination))
}

interface EngineerApi {
    @POST("plan") suspend fun plan(@Header("Authorization") token: String, @Body query: Map<String, String> = emptyMap()): Response<Plan>
    @POST("status") suspend fun status(@Header("Authorization") token: String, @Body event: VisitEvent): Response<Ack>
    @POST("gps") suspend fun gps(@Header("Authorization") token: String, @Body event: LocationEvent): Response<Ack>
    @POST("route") suspend fun route(@Body query: RouteQuery): Response<RouteResponse>
    @Streaming @GET("../roads.json") suspend fun roads(): Response<ResponseBody>
}

// Each queue entry contains the original immutable payload and a persisted retry schedule.
data class QueuedEvent(
    val visit: VisitEvent? = null,
    val location: LocationEvent? = null,
    val attempts: Int = 0,
    val retryAt: Long = 0
) {
    val shift get() = visit?.shift ?: requireNotNull(location).shift
}

data class LocalData(
    val plan: Plan? = null,
    val queue: List<QueuedEvent> = emptyList(),
    val refreshedAt: Long = 0,
    val refreshRequired: Boolean = false,
    val blocked: Boolean = false,
    val message: String? = null,
    val refreshPending: Boolean = false,
    val rejected: List<RejectedEvent> = emptyList()
)

data class RejectedEvent(val event: QueuedEvent, val reason: String)

data class PlanProjection(val plan: Plan?, val blockedShifts: Set<String>)

val nextStatus = mapOf("confirmed" to "en_route", "en_route" to "arrived", "arrived" to "in_progress", "in_progress" to "completed")
private val statusOrder = listOf("confirmed", "en_route", "arrived", "in_progress", "completed")

fun alreadyReached(current: String, requested: String): Boolean =
    statusOrder.indexOf(requested) >= 0 && statusOrder.indexOf(current) >= statusOrder.indexOf(requested)

fun createVisitEvent(shift: Shift, visit: Visit, now: Instant = Instant.now()): VisitEvent? {
    val current = shift.currentVisit ?: return null
    if (shift.status != "active" || shift.version < 1 || current.order != visit.order || current.status != visit.status) return null
    if (!runCatching {
            now >= OffsetDateTime.parse(shift.start).toInstant() && now <= OffsetDateTime.parse(shift.end).toInstant()
        }.getOrDefault(false)) return null
    val next = nextStatus[visit.status] ?: return null
    return VisitEvent(UUID.randomUUID().toString(), shift.shift, visit.order, shift.version, next, now.toString())
}

/** Apply a confirmed or queued transition without moving past an inconsistent server plan. */
fun Plan.applyVisitEvent(event: VisitEvent): Plan? {
    val shift = shifts.firstOrNull { it.shift == event.shift } ?: return null
    val visit = shift.orders.firstOrNull { it.order == event.order } ?: return null
    if (alreadyReached(visit.status, event.status)) return this
    if (shift.status != "active" || shift.version != event.version || shift.currentVisit?.order != event.order ||
        nextStatus[visit.status] != event.status) return null
    val updated = shift.copy(orders = shift.orders.map { if (it.order == event.order) it.copy(status = event.status) else it })
    return copy(shifts = shifts.map { if (it.shift == event.shift) updated else it })
}

/** The server snapshot stays separate from the optimistic view of the durable FIFO queue. */
fun LocalData.projection(): PlanProjection {
    var projected = plan
    val blockedShifts = rejected.mapNotNull { it.event.visit?.shift }.toMutableSet()
    for (entry in queue) {
        val event = entry.visit ?: continue
        if (event.shift in blockedShifts) continue
        val updated = projected?.applyVisitEvent(event)
        if (updated == null) blockedShifts.add(event.shift) else projected = updated
    }
    return PlanProjection(projected, blockedShifts)
}

fun LocalData.acceptHead(): LocalData {
    val head = queue.first()
    val visit = head.visit
    val confirmed = if (visit == null) plan else plan?.applyVisitEvent(visit)
    return copy(
        plan = confirmed ?: plan,
        queue = queue.drop(1),
        refreshRequired = refreshRequired || (visit != null && confirmed == null),
        refreshPending = refreshPending || visit != null
    )
}

/** Keep rejected data for review. Later events from a rejected visit's shift may depend on it. */
fun LocalData.rejectHead(reason: String): LocalData {
    val head = queue.first()
    val affected = if (head.visit != null) queue.filter { it.shift == head.shift } else listOf(head)
    val remaining = if (head.visit != null) queue.filterNot { it.shift == head.shift } else queue.drop(1)
    return copy(queue = remaining, rejected = rejected + affected.map { RejectedEvent(it, reason) })
}

fun LocalData.trackingShift(now: Instant = Instant.now()): String? {
    if (blocked || refreshRequired) return null
    val projection = projection()
    return projection.plan?.shifts?.firstOrNull { shift ->
        shift.shift !in projection.blockedShifts && shift.status == "active" && shift.currentVisit?.status == "en_route" &&
            runCatching { now < OffsetDateTime.parse(shift.end).toInstant() }.getOrDefault(false)
    }?.shift
}

fun statusLabel(status: String): String = when (status) {
    "planned" -> "Запланирована"
    "active" -> "Активная"
    "confirmed" -> "Подтверждена"
    "en_route" -> "В пути"
    "arrived" -> "На месте"
    "in_progress" -> "В работе"
    "completed" -> "Завершена"
    "cancelled", "canceled" -> "Отменена"
    else -> status
}

fun actionLabel(status: String): String = when (status) {
    "en_route" -> "Начать поездку"
    "arrived" -> "Я на месте"
    "in_progress" -> "Начать работу"
    "completed" -> "Завершить работу"
    else -> statusLabel(status)
}

val tyumen = ZoneId.of("Asia/Yekaterinburg")
private val locale = Locale("ru", "RU")
fun localTime(value: String): String = runCatching {
    DateTimeFormatter.ofPattern("HH:mm", locale).withZone(tyumen).format(OffsetDateTime.parse(value))
}.getOrDefault("—")
fun localDate(value: String): String = runCatching {
    DateTimeFormatter.ofPattern("d MMMM, EEEE", locale).withZone(tyumen).format(OffsetDateTime.parse(value))
}.getOrDefault("—")

fun localDay(value: String): LocalDate? = runCatching {
    OffsetDateTime.parse(value).atZoneSameInstant(tyumen).toLocalDate()
}.getOrNull()

fun Shift.includesDay(day: LocalDate): Boolean = runCatching {
    val from = day.atStartOfDay(tyumen).toInstant()
    val until = day.plusDays(1).atStartOfDay(tyumen).toInstant()
    OffsetDateTime.parse(start).toInstant() < until && OffsetDateTime.parse(end).toInstant() > from
}.getOrDefault(false)

fun calendarWeeks(month: YearMonth): List<List<LocalDate?>> {
    val leading = month.atDay(1).dayOfWeek.value - 1
    val total = ((leading + month.lengthOfMonth() + 6) / 7) * 7
    return List(total) { index ->
        val day = index - leading + 1
        if (day in 1..month.lengthOfMonth()) month.atDay(day) else null
    }.chunked(7)
}
