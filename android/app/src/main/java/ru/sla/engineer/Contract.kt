package ru.sla.engineer

import com.google.gson.annotations.SerializedName
import retrofit2.Response
import retrofit2.http.Body
import retrofit2.http.Header
import retrofit2.http.POST
import java.time.Instant
import java.time.OffsetDateTime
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

interface EngineerApi {
    @POST("plan") suspend fun plan(@Header("Authorization") token: String, @Body query: Map<String, String> = emptyMap()): Response<Plan>
    @POST("status") suspend fun status(@Header("Authorization") token: String, @Body event: VisitEvent): Response<Ack>
    @POST("gps") suspend fun gps(@Header("Authorization") token: String, @Body event: LocationEvent): Response<Ack>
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
    val message: String? = null
)

val nextStatus = mapOf("confirmed" to "en_route", "en_route" to "arrived", "arrived" to "in_progress", "in_progress" to "completed")
private val statusOrder = listOf("confirmed", "en_route", "arrived", "in_progress", "completed")

fun alreadyReached(current: String, requested: String): Boolean =
    statusOrder.indexOf(requested) >= 0 && statusOrder.indexOf(current) >= statusOrder.indexOf(requested)

fun createVisitEvent(shift: Shift, visit: Visit, now: Instant = Instant.now()): VisitEvent? {
    if (shift.status != "active" || shift.version < 1 || shift.currentVisit?.order != visit.order) return null
    val next = nextStatus[visit.status] ?: return null
    return VisitEvent(UUID.randomUUID().toString(), shift.shift, visit.order, shift.version, next, now.toString())
}

fun LocalData.trackingShift(now: Instant = Instant.now()): String? {
    if (blocked || refreshRequired) return null
    return plan?.shifts?.firstOrNull { shift ->
        shift.status == "active" && shift.currentVisit?.status == "en_route" &&
            runCatching { now < OffsetDateTime.parse(shift.end).toInstant() }.getOrDefault(false) &&
            queue.none { it.visit?.shift == shift.shift }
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

private val tyumen = ZoneId.of("Asia/Yekaterinburg")
private val locale = Locale("ru", "RU")
fun localTime(value: String): String = runCatching {
    DateTimeFormatter.ofPattern("HH:mm", locale).withZone(tyumen).format(OffsetDateTime.parse(value))
}.getOrDefault("—")
fun localDate(value: String): String = runCatching {
    DateTimeFormatter.ofPattern("d MMMM, EEEE", locale).withZone(tyumen).format(OffsetDateTime.parse(value))
}.getOrDefault("—")
