package id.minierp.mobile.feature

import id.minierp.mobile.core.model.formatPlate

import androidx.compose.foundation.layout.*
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.unit.dp
import id.minierp.mobile.core.model.Visit
import id.minierp.mobile.core.ui.*

@Composable
fun CancellationSection(vm: OperationsViewModel, state: OperationsState, visit: Visit) {
    val c = visit.cancellation
    if (c == null && (visit.status == "exited" || !state.can("visits.cancel.request"))) return
    val mode = if(c == null) "request" else if(c.empty_confirmed_at == null) "empty" else if(c.approved_at == null) "approve" else "done"
    val permission = when(mode) { "request" -> "visits.cancel.request"; "empty" -> "visits.cancel.confirm_empty"; else -> "visits.cancel.approve" }
    var note by rememberSaveable(mode) { mutableStateOf("") }
    var checked by rememberSaveable(mode) { mutableStateOf(false) }
    var waive by rememberSaveable(mode) { mutableStateOf(false) }
    var weight by rememberSaveable { mutableStateOf("") }
    var pending by remember { mutableStateOf<Pair<String,Map<String,Any>>?>(null) }
    val title = when(mode) { "request" -> "Ajukan batal muat"; "empty" -> "Konfirmasi kendaraan kosong"; else -> "Setujui pembatalan" }
    FormSection(if(c == null) "Tidak jadi muat?" else "Pembatalan muat", "Satpam memeriksa kendaraan kosong dan menyetujui pembatalan, lalu mengonfirmasi kendaraan keluar.") {
        c?.let {
            InfoRow("Alasan", it.reason)
            InfoRow("Pengaju", "${it.requester_name} · ${it.created_at}")
            InfoRow("Pemeriksaan kosong", if(it.empty_confirmed_at != null) "${it.empty_confirmer_name} · ${it.empty_note}" else "Menunggu")
            InfoRow("Persetujuan", if(it.approved_at != null) "${it.approver_name} · ${it.approval_note}" else "Menunggu")
            InfoRow("Timbang batal", if(it.weighed_at != null) "${it.empty_weight} kg · ${it.weigher_name}" else if(it.waive_weighing && !visit.cancellation_weighing_required) "Dikecualikan petugas berwenang" else "Wajib timbang kosong")
            it.returns.orEmpty().forEach { r -> val l = visit.loads.orEmpty().find { it.id == r.load_id }; InfoRow("Dikembalikan: ${l?.item?.name}", "${r.qty} ${l?.unit}") }
        }
        if (mode != "done" && visit.status != "exited" && state.can(permission)) {
            Field(if(mode == "request") "Alasan batal" else "Catatan pemeriksaan / persetujuan", note, enabled = !state.busy) { note = it }
            if(mode == "empty") {
                visit.loads.orEmpty().forEach { Text("Kembalikan seluruh ${it.item.name}: ${it.qty} ${it.unit}") }
                Row { Checkbox(checked, { checked = it }, enabled = !state.busy); Text("Saya memeriksa kendaraan kosong dan seluruh muatan telah dikembalikan.", Modifier.padding(top=12.dp)) }
            }
            if(mode == "approve" && !visit.cancellation_weighing_required && state.can("visits.cancel.waive_weighing")) Row { Checkbox(waive, { waive = it }, enabled = !state.busy); Text("Izinkan tanpa timbang kosong. Jelaskan alasan pada catatan.", Modifier.padding(top=12.dp)) }
            OutlinedButton(onClick = {
                pending = when(mode) {
                    "request" -> "cancellation" to mapOf("reason" to note.trim())
                    "empty" -> "cancellation/confirm-empty" to mapOf("note" to note.trim(), "empty_confirmed" to checked, "returns" to visit.loads.orEmpty().map { mapOf("load_id" to it.id, "qty" to it.qty) })
                    else -> "cancellation/approve" to mapOf("note" to note.trim(), "waive_weighing" to waive)
                }
            }, enabled = !state.busy && note.trim().length in 3..500 && (mode != "empty" || checked), modifier = Modifier.fillMaxWidth()) { Text(title) }
        }
        if(c?.empty_confirmed_at != null && c.weighed_at == null && visit.status != "exited" && state.can("weighings.create")) {
            Field("Berat kosong aktual (kg)", weight, keyboard = KeyboardType.Decimal, enabled = !state.busy) { weight = it }
            Button(onClick = { number(weight)?.let { pending = "cancellation/weigh" to mapOf("weight" to it) } }, enabled = !state.busy && number(weight) != null, modifier = Modifier.fillMaxWidth()) { Text("Simpan timbang kosong") }
        }
        if(visit.outcome == "cancelled") Text("Selesai · kendaraan keluar tanpa muatan", style = MaterialTheme.typography.titleMedium)
    }
    if(pending != null) AlertDialog(onDismissRequest = { if(!state.busy) pending = null }, title = { Text("Konfirmasi tindakan pembatalan?") }, text = { Text("${formatPlate(visit.vehicle.plate)}. Tindakan, identitas petugas, dan pengembalian muatan akan tercatat. Pastikan kondisi fisik sudah sesuai.") }, confirmButton = { TextButton(enabled = !state.busy, onClick = { pending?.let { vm.action(it.first,it.second) }; pending = null }) { Text("Ya, konfirmasi") } }, dismissButton = { TextButton(onClick = { pending = null }) { Text("Kembali") } })
}
