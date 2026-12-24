package id.minierp.mobile.core.model

import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class CanExitTest {
    private fun visit(weighing: Weighing?) = Visit(
        id = "1", queue_number = "A1", driver_name = "Budi", phone = "0800000000",
        vehicle = Vehicle("AA1234BC"), expedition = Expedition(1, "Ekspedisi"), status = "waiting_exit",
        loads = listOf(Load(1, Item(1, "Barang", "sak"), 1.0, "sak")),
        weighing = weighing, gate_out = null,
    )

    @Test fun emptyWeighingOnlyCannotExit() = assertFalse(visit(Weighing(1000.0, null, null)).canExit())

    @Test fun loadedWeighingWithoutEmptyCanExit() = assertTrue(visit(Weighing(null, 2000.0, null)).canExit())
}
