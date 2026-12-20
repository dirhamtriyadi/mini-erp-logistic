package id.minierp.mobile.core.model

data class AccessRole(val id: Long, val name: String)

data class Principal(
    val user_id: Long,
    val name: String,
    val phone: String,
    val roles: List<AccessRole>,
    val permissions: List<String>,
) {
    fun can(key: String) = permissions.contains(key)
}

data class Session(val token: String, val user: Principal)

data class OTPResponse(val message: String, val dev_code: String?)

data class Item(val id: Long, val name: String, val unit: String)

data class Expedition(val id: Long, val name: String)

data class Vehicle(val plate: String)

data class Load(val id: Long, val item: Item, val qty: Double, val unit: String)

data class Weighing(val empty_weight: Double, val loaded_weight: Double, val net_weight: Double)

data class GateOut(val user_id: Long, val user_name: String, val created_at: String)

data class Visit(
    val id: String,
    val queue_number: String,
    val driver_name: String,
    val phone: String,
    val vehicle: Vehicle,
    val expedition: Expedition,
    val status: String,
    val loads: List<Load>?,
    val weighing: Weighing?,
    val gate_out: GateOut?,
)

data class VisitPage(val data: List<Visit>, val total: Int, val page: Int)

val statusLabels =
    mapOf(
        "registered" to "Registrasi",
        "queued" to "Antri muat",
        "loading" to "Proses muat",
        "loaded" to "Menunggu timbang",
        "weighed" to "Selesai timbang",
        "waiting_exit" to "Menunggu keluar",
        "exited" to "Keluar",
    )

data class PageMeta(
    val page: Int,
    val per_page: Int,
    val total: Int,
    val total_pages: Int,
    val has_next: Boolean,
    val has_previous: Boolean,
)

data class ApiResponse<T>(
    val success: Boolean,
    val message: String,
    val data: T,
    val meta: PageMeta?,
)
