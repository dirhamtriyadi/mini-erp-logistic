package id.minierp.mobile.core.ui

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import id.minierp.mobile.core.data.Repository
import id.minierp.mobile.core.model.*
import java.util.UUID
import kotlinx.coroutines.Job
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import org.json.JSONObject
import retrofit2.HttpException

data class OperationsState(
 val editing: Boolean = false,
 val trash: List<TrashEntry> = emptyList(),
 val trashPage:Int=1,
 val trashTotal:Int=0,
    val user: Principal? = null,
    val busy: Boolean = false,
    val error: String? = null,
    val message: String? = null,
    val visits: List<Visit> = emptyList(),
    val selected: Visit? = null,
    val selectedVehicle: VehicleLookup? = null,
    val vehicles: List<VehicleIdentity> = emptyList(),
    val vehiclePage: Int = 1,
    val vehicleTotal: Int = 0,
    val items: List<Item> = emptyList(),
    val expeditions: List<Expedition> = emptyList(),
    val vehicleTypes: List<VehicleType> = emptyList(),
    val page: Int = 1,
    val total: Int = 0,
) {
    fun can(key: String) = user?.can(key) == true
}

class OperationsViewModel : ViewModel() {
    private val repository = Repository()
    private var refreshJob: Job? = null
    private var query = ""
    private var currentPage = 1
    private var statusFilter: String? = null
    private var sortBy = "created_at"
    private var order = "desc"
    private val mutable = MutableStateFlow(OperationsState())
    val state = mutable.asStateFlow()

    private fun run(block: suspend () -> Unit) {
        if (mutable.value.busy) return
        viewModelScope.launch {
            mutable.update { it.copy(busy = true, error = null, message = null) }
            try {
                block()
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                val message =
                    if (e is HttpException) {
                        runCatching {
                                JSONObject(e.response()?.errorBody()?.string().orEmpty())
                                    .optString("message", "Permintaan gagal")
                            }
                            .getOrDefault("Permintaan gagal")
                    } else e.message ?: "Koneksi gagal"
                val failedPath = (e as? HttpException)?.response()?.raw()?.request?.url?.encodedPath
                val isLoginRequest = failedPath in setOf(
                    "/api/v1/auth/login",
                    "/api/v1/auth/driver/contact",
                )
                // A rejected login/contact request is not an expired session. Only protected
                // requests made with an existing session should force sign-out.
                val hasSession = mutable.value.user != null && !repository.token.isNullOrBlank()
                if (e is HttpException && e.code() == 401 && hasSession && !isLoginRequest) {
                    refreshJob?.cancel()
                    repository.clear()
                    mutable.value = OperationsState(error = "Sesi berakhir. Silakan login kembali.")
                } else {
                    if (e is HttpException && e.code() == 409) {
                        val id = mutable.value.selected?.id
                        if (id != null) {
                            try {
                                val visit = repository.api.visit(id).data
                                mutable.update { it.copy(selected = visit) }
                            } catch (cancelled: CancellationException) {
                                throw cancelled
                            } catch (_: Exception) {
                                // Preserve the original conflict when refreshing also fails.
                            }
                        }
                    }
                    mutable.update { it.copy(error = message) }
                }
            } finally {
                mutable.update { it.copy(busy = false) }
            }
        }
    }

    private suspend fun signedIn(session: Session) {
        refreshJob?.cancel()
        repository.clear()
        query = ""; currentPage = 1; statusFilter = null; sortBy = "created_at"; order = "desc"
        repository.token = session.token
        mutable.update { it.copy(user = session.user) }
        reload()
    }

    private suspend fun reload(query: String = this.query, page: Int = currentPage) {
        val user = repository.api.me().data
        val visits =
            if (user.can("visits.read") || user.can("visits.read.own"))
                repository.api.visits(query, page, statusFilter, sortBy, order)
            else ApiResponse(true, "OK", emptyList(), PageMeta(page, 50, 0, 0, false, false))
        val items = if (user.can("items.read")) repository.items() else emptyList()
        val vehicleTypes =
            if (user.can("vehicle_types.read") || user.can("vehicle_types.manage")) repository.vehicleTypes() else emptyList()
        val expeditions =
            if (user.can("expeditions.read")) repository.expeditions() else emptyList()
        mutable.update {
            it.copy(
                user = user,
                visits = visits.data,
                items = items,
                expeditions = expeditions,
                vehicleTypes = vehicleTypes,
                page = page,
                total = visits.meta?.total ?: 0,
            )
        }
    }

    fun login(username: String, password: String) = run {
        signedIn(repository.api.login(mapOf("username" to username, "password" to password)).data)
    }

    fun driverContact(phone: String) = run {
        signedIn(repository.api.driverContact(mapOf("phone" to phone)).data)
    }

    fun refresh(query: String = this.query, page: Int = currentPage, status: String? = statusFilter, sort: String = sortBy, direction: String = order, forceCatalog: Boolean = false) {
        refreshJob?.cancel()
        refreshJob = viewModelScope.launch {
            // A search entered during an API action must not be silently dropped.
            mutable.first { !it.busy }
            if (mutable.value.user == null) return@launch
            this@OperationsViewModel.query = query
            currentPage = page; statusFilter = status; sortBy = sort; order = direction
            run {
                if (forceCatalog) repository.invalidateCatalog()
                reload(query, page)
            }
        }
    }

    fun select(id: String) = run {
        val visit = repository.api.visit(UUID.fromString(id).toString()).data
        mutable.update { it.copy(selected = visit, selectedVehicle = null) }
    }

    fun scan(raw: String) {
        try {
            val payload = if (raw.trim().startsWith("{")) JSONObject(raw) else JSONObject().put("id", raw.trim())
            if (payload.has("vehicle_id")) selectVehicle(payload.getString("vehicle_id")) else select(payload.getString("id"))
        } catch (_: Exception) { error("QR tidak valid") }
    }

    fun selectVehicle(qr: String) = run {
        val vehicle = repository.api.vehicle(UUID.fromString(qr).toString()).data
        mutable.update { it.copy(selectedVehicle = vehicle, selected = null) }
    }

    fun searchVehicles(query: String = "", page: Int = 1) = run {
        val result = repository.api.vehicles(query, page)
        mutable.update { it.copy(vehicles = result.data, vehiclePage = page, vehicleTotal = result.meta?.total ?: 0) }
    }

    fun enterVehicle(name: String, phone: String, expedition: Long) = run {
        val vehicle = mutable.value.selectedVehicle ?: return@run
        val visit = repository.api.entry(vehicle.vehicle.qr_code, mapOf("previous_visit_id" to vehicle.last_visit_id, "driver_name" to name, "phone" to phone, "expedition_id" to expedition)).data
        mutable.update { it.copy(selected = visit, selectedVehicle = null) }
        reload()
    }

    fun register(plate: String, name: String, expedition: Long, phone: String) = run {
        val vehicle = repository.api.register(mapOf("plate" to plate, "driver_name" to name, "expedition_id" to expedition, "phone" to phone)).data
        mutable.update { it.copy(selectedVehicle = VehicleLookup(vehicle, null, ""), selected = null) }
        reload()
    }

    fun action(action: String, body: Map<String, Any> = emptyMap()) = run {
        val id = mutable.value.selected?.id ?: return@run
        repository.api.action(id, action, body)
        val visit = repository.api.visit(id).data
        mutable.update { it.copy(selected = visit) }
        reload()
    }

    fun setVehicleType(vehicleType: Long) = run {
        val id = mutable.value.selected?.id ?: return@run
        val visit = repository.api.setVehicleType(id, mapOf("vehicle_type_id" to vehicleType)).data
        mutable.update { it.copy(selected = visit, message = "Tipe mobil disimpan") }
        reload()
    }

    fun revise(load: Long, qty: Double, reason: String) = run {
        val id = mutable.value.selected?.id ?: return@run
        val visit = repository.api.revise(id, load, mapOf("qty" to qty, "reason" to reason)).data
        mutable.update { it.copy(selected = visit) }
        reload()
    }


    fun editIdentity() {mutable.update{it.copy(editing=true)}}
    fun saveIdentity(resource:String,id:String,body:Map<String,Any>)=run {
        repository.api.editIdentity(resource,id,body)
        if(resource=="vehicles") {val row=repository.api.vehicle(id).data;mutable.update{it.copy(selectedVehicle=row)}}
        else {val row=repository.api.visit(id).data;mutable.update{it.copy(selected=row)}}
        mutable.update{it.copy(editing=false,message="Perubahan berhasil disimpan")}
        reload()
    }
    fun deleteIdentity(resource:String,id:String,reason:String)=run {
        repository.api.softDelete(resource,id,mapOf("reason" to reason.trim()))
        mutable.update{it.copy(selected=null,selectedVehicle=null,editing=false,message="Data dipindahkan ke Sampah")}
        reload()
        if(resource=="vehicles") {val rows=repository.api.vehicles().data;mutable.update{it.copy(vehicles=rows)}}
    }
    fun loadTrash(resource:String,q:String="",page:Int=1)=run {
        mutable.update{it.copy(trash=emptyList(),trashTotal=0,trashPage=page)}
        val result=repository.api.trash(resource,q,page)
        mutable.update{it.copy(trash=result.data,trashPage=page,trashTotal=result.meta?.total?:0)}
    }
    fun manageTrash(resource:String,action:String,ids:List<String>,all:Boolean,reason:String,onDone:()->Unit)=run {
        val body=mutableMapOf<String,Any>("reason" to reason.trim())
        if(all)body["all"]=true else body["ids"]=ids
        repository.api.manageTrash(resource,action,body)
        val result=repository.api.trash(resource)
        mutable.update{it.copy(trash=result.data,trashPage=1,trashTotal=result.meta?.total?:0,message="Sampah berhasil diperbarui")}
        onDone()
    }

    fun error(message: String) {
        mutable.update { it.copy(error = message) }
    }

    fun changePassword(current: String, new: String) = run {
        refreshJob?.cancel()
        val response = repository.api.changePassword(mapOf("current_password" to current, "new_password" to new))
        if (!response.isSuccessful) throw HttpException(response)
        repository.clear()
        mutable.value = OperationsState(message = "Password berhasil diganti. Silakan login kembali.")
    }

    fun back() {
        if(mutable.value.editing){mutable.update{it.copy(editing=false)};return}
        mutable.update { it.copy(selected = null, selectedVehicle = null, error = null, message = null) }
    }

    fun logout() = run {
        refreshJob?.cancel()
        val response = repository.api.logout()
        if (!response.isSuccessful) throw HttpException(response)
        repository.clear()
        mutable.value = OperationsState()
    }
}
