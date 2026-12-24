package id.minierp.mobile.core.model

data class AccessRole(val id: Long, val name: String)

data class Principal(
    val user_id: Long,
    val name: String,
    val phone: String,
    val roles: List<AccessRole>,
    val permissions: List<String>,
    val driver_session_id: String? = null,
) {
    fun can(key: String) = permissions.contains(key)
}

data class Session(val token: String, val user: Principal)

data class Item(val id: Long, val name: String, val unit: String, val unit_weight_kg:Double?=null)

data class Expedition(val id: Long, val name: String)

data class VehicleType(val id: Long, val name: String, val active: Boolean = true)

data class Vehicle(val plate: String, val qr_code: String? = null)
data class VehicleIdentity(val id: Long, val qr_code: String, val plate: String, val driver_name: String, val phone: String, val expedition_id: Long?, val expedition: Expedition?)
data class ActiveVisitSummary(val id: String, val queue_number: String, val status: String)
data class VehicleLookup(val vehicle: VehicleIdentity, val active_visit: ActiveVisitSummary?, val last_visit_id: String)
data class GateEntry(val user_name: String, val created_at: String)
data class LoadReturn(val load_id: Long, val qty: Double)
data class Cancellation(val reason: String, val requester_name: String, val created_at: String, val empty_confirmed_at: String?, val empty_confirmer_name: String, val empty_note: String, val approved_at: String?, val approver_name: String, val approval_note: String, val waive_weighing: Boolean, val weighed_at: String?, val empty_weight: Double?, val weigher_name: String, val returns: List<LoadReturn>?, val cancelled_at: String? = null, val canceller_name: String = "")

data class Load(val id: Long, val item: Item, val qty: Double, val unit: String, val unit_weight_kg:Double?=null)

// Timbang kosong opsional: berat bisa null sampai masing-masing penimbangan tercatat.
data class Weighing(
    val empty_weight: Double?,
    val loaded_weight: Double?,
    val net_weight: Double?,
    val empty_weighed_at: String? = null,
    val loaded_weighed_at: String? = null,
)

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
    val gate_entry: GateEntry? = null,
    val cancellation: Cancellation? = null,
    val cancellation_weighing_required: Boolean = false,
    val outcome: String? = null,
 val weight_comparison:WeightComparison?=null,
    val vehicle_type_id: Long? = null,
    val vehicle_type_name_at_load: String? = null,
)

data class VisitPage(val data: List<Visit>, val total: Int, val page: Int)

val statusLabels =
    mapOf(
        "registered" to "Registrasi",
        "queued" to "Antri muat",
        "loading" to "Proses muat",
        "loaded" to "Menunggu timbang",
        "weighed" to "Selesai timbang",
        "waiting_exit" to "Parkir · urus surat jalan",
        "exited" to "Keluar",
        "cancel_requested" to "Pengajuan batal muat",
        "cancelled_waiting_exit" to "Batal · menunggu keluar",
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

fun Visit.canExit(): Boolean {
    val c = cancellation
    if (status == "cancelled_waiting_exit") return c?.cancelled_at != null && c.empty_confirmed_at != null
    return status in listOf("weighed", "waiting_exit") && weighing?.loaded_weight != null && !loads.isNullOrEmpty()
}

data class TrashEntry(val id: String, val name: String, val deleted_at: String)

data class WeightComparison(val expected_net_weight:Double?,val actual_net_weight:Double?,val difference:Double?,val status:String,val missing_reference_count:Int)
