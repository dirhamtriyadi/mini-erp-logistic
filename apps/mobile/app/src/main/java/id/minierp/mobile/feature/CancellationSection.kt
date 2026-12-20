package id.minierp.mobile.feature

import androidx.compose.foundation.layout.*
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.unit.dp
import id.minierp.mobile.core.model.Visit
import id.minierp.mobile.core.model.formatPlate
import id.minierp.mobile.core.ui.*

@Composable
fun CancellationSection(vm: OperationsViewModel, state: OperationsState, visit: Visit) {
    val c = visit.cancellation
    val mayCancel = c?.cancelled_at == null && visit.status !in listOf("exited", "cancelled_waiting_exit") && state.can("visits.cancel.request")
    if (c == null && !mayCancel) return
    var reason by rememberSaveable(visit.id) { mutableStateOf(c?.reason.orEmpty()) }
    var checked by rememberSaveable(visit.id) { mutableStateOf(false) }
    var waive by rememberSaveable(visit.id) { mutableStateOf(false) }
    var weight by rememberSaveable(visit.id) { mutableStateOf("") }
    var pending by remember { mutableStateOf<Pair<String, Map<String,Any>>?>(null) }
    FormSection(if (c?.cancelled_at != null) "Batal muat tercatat" else "Batalkan muat", "Keputusan satpam langsung berlaku. Waktu keluar dicatat terpisah saat kendaraan meninggalkan gerbang.") {
        c?.let {
            InfoRow("Alasan", it.reason)
            InfoRow("Petugas pembatal", if(it.cancelled_at != null) "${it.canceller_name} · ${it.cancelled_at}" else "Pengajuan lama: satpam perlu menetapkan pembatalan di bawah.")
            InfoRow("Pemeriksaan kosong", if(it.empty_confirmed_at != null) "${it.empty_confirmer_name} · ${it.empty_confirmed_at}" else "Belum dicatat")
            InfoRow("Timbang batal", if(it.weighed_at != null) "${it.empty_weight} kg · ${it.weigher_name}" else if(it.waive_weighing && !visit.cancellation_weighing_required) "Dikecualikan oleh satpam berwenang" else "Wajib timbang kosong sebelum keluar")
            it.returns.orEmpty().forEach { r -> val l=visit.loads.orEmpty().find { it.id==r.load_id }; InfoRow("Dikembalikan: ${l?.item?.name}", "${r.qty} ${l?.unit}") }
        }
        if (mayCancel) {
            Field("Alasan batal muat", reason, enabled = !state.busy) { reason=it }
            visit.loads.orEmpty().forEach { Text("Kembalikan seluruh ${it.item.name}: ${it.qty} ${it.unit}") }
            Row { Checkbox(checked, { checked=it }, enabled = !state.busy); Text("Saya sudah memeriksa kendaraan kosong dan seluruh muatan telah dikembalikan.", Modifier.padding(top=12.dp)) }
            if (!visit.cancellation_weighing_required && state.can("visits.cancel.waive_weighing")) Row { Checkbox(waive, { waive=it }, enabled = !state.busy); Text("Izinkan tanpa timbang kosong. Jelaskan pada alasan pembatalan.", Modifier.padding(top=12.dp)) }
            Button(onClick = { pending="cancellation" to mapOf("reason" to reason.trim(), "empty_confirmed" to checked, "returns" to visit.loads.orEmpty().map { mapOf("load_id" to it.id,"qty" to it.qty) }, "waive_weighing" to waive) }, enabled = !state.busy && checked && reason.trim().length in 3..500, modifier = Modifier.fillMaxWidth(), colors = ButtonDefaults.buttonColors(containerColor=MaterialTheme.colorScheme.error)) { Text("Batalkan muat") }
        }
        if (visit.status=="cancelled_waiting_exit" && c?.cancelled_at != null && c.empty_confirmed_at != null && c.weighed_at == null && state.can("weighings.create")) {
            Field("Berat kosong aktual (kg)",weight,keyboard=KeyboardType.Decimal,enabled = !state.busy) { weight=it }
            Button(onClick = { number(weight)?.let { pending="cancellation/weigh" to mapOf("weight" to it) } },enabled = !state.busy && number(weight)!=null,modifier=Modifier.fillMaxWidth()) { Text("Simpan timbang kosong") }
        }
        if(visit.outcome=="cancelled") Text("Selesai · kendaraan keluar tanpa muatan",style=MaterialTheme.typography.titleMedium)
    }
    if(pending!=null) {
        val cancelling=pending?.first=="cancellation"
        AlertDialog(onDismissRequest={if(!state.busy)pending=null},title={Text(if(cancelling)"Batalkan muat kendaraan ini?" else "Simpan timbang kosong?")},text={Text("${formatPlate(visit.vehicle.plate)}. "+if(cancelling)"Pembatalan langsung berlaku, tanpa tahap persetujuan berikutnya. Alasan, petugas, dan pengembalian muatan tercatat." else "Berat kosong aktual dan nama petugas akan dicatat.")},confirmButton={TextButton(enabled = !state.busy,onClick={pending?.let {vm.action(it.first,it.second)};pending=null}){Text(if(cancelling)"Ya, batalkan" else "Simpan")}},dismissButton={TextButton(onClick={pending=null}){Text("Kembali")}})
    }
}
