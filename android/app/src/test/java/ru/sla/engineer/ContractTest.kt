package ru.sla.engineer

import com.google.gson.Gson
import org.junit.Assert.*
import org.junit.Test
import java.time.Instant
import java.time.LocalDate
import java.time.YearMonth

class ContractTest {
    private val now = Instant.parse("2027-01-11T04:00:00Z")
    private fun visit(id: String, status: String, sequence: Int) = Visit(id, status, "Адрес", "Монтаж",
        listOf(65.53, 57.16), now.toString(), now.toString(), 60, sequence, null, null, null)
    private fun shift(vararg visits: Visit, status: String = "active") = Shift("shift", 3, status,
        now.minusSeconds(60).toString(), now.plusSeconds(3600).toString(), "Тюмень", listOf(65.53, 57.16), visits.toList())

    @Test fun onlyFirstUnfinishedVisitCanAdvance() {
        val first = visit("first", "confirmed", 1)
        val second = visit("second", "confirmed", 2)
        val shift = shift(second, first)
        assertNull(createVisitEvent(shift, second, now))
        assertNull(createVisitEvent(shift.copy(status = "planned"), first, now))
        val event = requireNotNull(createVisitEvent(shift, first, now))
        assertEquals("en_route", event.status)
        assertEquals(3, event.version)
        assertEquals(now.toString(), event.recordedAt)
        assertNotEquals(event.eventId, createVisitEvent(shift, first, now)?.eventId)
    }

    @Test fun queueRoundTripPreservesOriginalPayload() {
        val visit = visit("first", "en_route", 1)
        val event = requireNotNull(createVisitEvent(shift(visit), visit, now))
        val queued = LocalData(queue = listOf(QueuedEvent(visit = event, attempts = 2, retryAt = 123)))
        val restored = Gson().fromJson(Gson().toJson(queued), LocalData::class.java)
        assertEquals(event, restored.queue.first().visit)
        assertEquals(123L, restored.queue.first().retryAt)
        assertEquals(2, restored.queue.first().attempts)
    }

    @Test fun trackingStopsAtArrivalEvenWhileEventIsPending() {
        val visit = visit("first", "en_route", 1)
        val activeShift = shift(visit)
        val local = LocalData(plan = Plan(listOf(activeShift)))
        assertEquals("shift", local.trackingShift(now))
        assertNull(local.trackingShift(now.plusSeconds(3600)))
        val arrival = createVisitEvent(activeShift, visit, now)
        assertNull(local.copy(queue = listOf(QueuedEvent(visit = arrival))).trackingShift(now))
        assertNull(local.copy(plan = Plan(listOf(shift(visit.copy(status = "arrived"))))).trackingShift(now))
        assertNull(local.copy(blocked = true).trackingShift(now))
        assertNull(local.copy(refreshRequired = true).trackingShift(now))
    }

    @Test fun contractUsesTyumenTimeAndMonotonicStatusReconciliation() {
        assertEquals("09:00", localTime(now.toString()))
        assertEquals("09:00", localTime("2027-01-11T09:00:00+05:00"))
        assertTrue(alreadyReached("in_progress", "arrived"))
        assertFalse(alreadyReached("confirmed", "arrived"))
        assertFalse(alreadyReached("cancelled", "arrived"))
        assertEquals(Plan(), Gson().fromJson("{\"shifts\":[]}", Plan::class.java))
    }

    @Test fun backendVisitDetailsAreAnObject() {
        val details = Gson().fromJson("""{"Entrance":"2","Floor":"3","Apartment":"12","Note":"Позвонить"}""", VisitDetails::class.java)
        assertEquals("Подъезд 2 · Этаж 3 · Квартира 12 · Позвонить", details.description())
    }

    @Test fun offlineTransitionsAndGpsCanBeQueuedInOrderAcrossVisits() {
        val first = visit("first", "confirmed", 1)
        val second = visit("second", "confirmed", 2)
        val original = Plan(listOf(shift(first, second)))
        var local = LocalData(plan = original)
        fun append(order: String, status: String, at: Instant) {
            val projected = requireNotNull(local.projection().plan).shifts.single()
            val event = requireNotNull(createVisitEvent(projected, projected.orders.first { it.order == order }, at))
            assertEquals(status, event.status)
            local = local.copy(queue = local.queue + QueuedEvent(visit = event))
        }

        append("first", "en_route", now)
        assertEquals("shift", local.trackingShift(now))
        val gps = LocationEvent("gps-id", "shift", now.plusSeconds(10).toString(), 57.16, 65.53, 4f)
        local = local.copy(queue = local.queue + QueuedEvent(location = gps))
        append("first", "arrived", now.plusSeconds(20))
        assertNull(local.trackingShift(now.plusSeconds(20)))
        append("first", "in_progress", now.plusSeconds(21))
        append("first", "completed", now.plusSeconds(22))
        append("second", "en_route", now.plusSeconds(23))
        assertEquals("shift", local.trackingShift(now.plusSeconds(23)))
        assertEquals("confirmed", local.plan!!.shifts.single().orders.first().status)
        assertEquals("completed", local.projection().plan!!.shifts.single().orders.first().status)
        assertEquals("en_route", local.projection().plan!!.shifts.single().currentVisit?.status)
        assertEquals(6, local.queue.map { it.visit?.eventId ?: it.location?.eventId }.distinct().size)
        assertEquals(gps, local.queue[1].location)

        val restored = Gson().fromJson(Gson().toJson(local), LocalData::class.java)
        assertEquals(local, restored)
        val expectedProjection = restored.projection().plan
        var delivered = restored
        repeat(restored.queue.size) {
            delivered = delivered.acceptHead()
            assertEquals(expectedProjection, delivered.projection().plan)
        }
        assertTrue(delivered.queue.isEmpty())
        assertFalse(delivered.refreshRequired)
        assertTrue(delivered.refreshPending)
        assertEquals(expectedProjection, delivered.plan)
    }

    @Test fun serverPlanChangeDoesNotAdvanceInvalidOfflineChain() {
        val first = visit("first", "confirmed", 1)
        val active = shift(first)
        val event = requireNotNull(createVisitEvent(active, first, now))
        val other = active.copy(shift = "other")
        val otherEvent = requireNotNull(createVisitEvent(other, first, now))
        val gps = LocationEvent("gps", active.shift, now.toString(), 57.16, 65.53, null)
        val queue = listOf(QueuedEvent(visit = event), QueuedEvent(location = gps), QueuedEvent(visit = otherEvent))
        val local = LocalData(plan = Plan(listOf(active.copy(version = 4), other)), queue = queue)
        assertEquals(setOf(active.shift), local.projection().blockedShifts)
        assertEquals("confirmed", local.projection().plan!!.shifts.first().orders.first().status)
        assertEquals("en_route", local.projection().plan!!.shifts.last().orders.first().status)
        val rejected = local.rejectHead("План изменился")
        assertEquals(queue.take(2), rejected.rejected.map { it.event })
        assertEquals(listOf(queue.last()), rejected.queue)
        assertTrue(active.shift in rejected.projection().blockedShifts)
    }

    @Test fun duplicateDeliveryDoesNotRegressNewerServerStatus() {
        val confirmed = visit("first", "confirmed", 1)
        val event = requireNotNull(createVisitEvent(shift(confirmed), confirmed, now))
        val plan = Plan(listOf(shift(confirmed.copy(status = "arrived"))))
        val local = LocalData(plan = plan, queue = listOf(QueuedEvent(visit = event)))
        assertEquals(plan, local.acceptHead().plan)
    }

    @Test fun previousEncryptedDataFormatLoadsWithEmptyRejectedList() {
        val restored = Gson().fromJson("""{"queue":[],"refreshRequired":false,"blocked":false}""", LocalData::class.java)
        assertTrue(restored.rejected.isEmpty())
        assertFalse(restored.refreshPending)
        assertEquals(PlanProjection(null, emptySet()), restored.projection())
    }

    @Test fun calendarUsesMondayFirstAndIncludesOvernightShifts() {
        val month = YearMonth.of(2027, 1)
        val weeks = calendarWeeks(month)
        assertTrue(weeks.all { it.size == 7 })
        assertEquals(LocalDate.of(2027, 1, 1), weeks.first()[4])
        assertEquals(31, weeks.flatten().count { it != null })
        val overnight = shift(visit("one", "confirmed", 1)).copy(start = "2027-01-11T23:00:00+05:00", end = "2027-01-12T02:00:00+05:00")
        assertTrue(overnight.includesDay(LocalDate.of(2027, 1, 11)))
        assertTrue(overnight.includesDay(LocalDate.of(2027, 1, 12)))
        assertFalse(overnight.includesDay(LocalDate.of(2027, 1, 13)))
        assertEquals(LocalDate.of(2027, 1, 12), localDay("2027-01-11T22:00:00Z"))
    }

    @Test fun routeUsesDepotOrPreviousVisitAndCorrectCoordinateOrder() {
        val first = visit("first", "confirmed", 1).copy(point = listOf(65.54, 57.17))
        val second = visit("second", "confirmed", 2).copy(point = listOf(65.57, 57.18))
        val shift = shift(first, second).copy(depot = listOf(65.52, 57.15))
        assertEquals(listOf(RoutePoint(57.15, 65.52), RoutePoint(57.17, 65.54)), shift.routeTo(first)?.points)
        assertEquals(listOf(RoutePoint(57.17, 65.54), RoutePoint(57.18, 65.57)), shift.routeTo(second)?.points)
        assertNull(listOf(57.0).routePoint())
    }
}
