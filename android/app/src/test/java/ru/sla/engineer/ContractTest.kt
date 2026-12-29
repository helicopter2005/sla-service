package ru.sla.engineer

import com.google.gson.Gson
import org.junit.Assert.*
import org.junit.Test
import java.time.Instant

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
}
