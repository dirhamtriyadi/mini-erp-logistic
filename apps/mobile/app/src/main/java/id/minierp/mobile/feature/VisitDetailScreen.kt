package id.minierp.mobile.feature

import id.minierp.mobile.core.model.formatPlate

import android.graphics.Bitmap
import android.content.Intent
import android.net.Uri
import androidx.compose.ui.platform.LocalContext
import androidx.compose.foundation.Image
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.outlined.*
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.asImageBitmap
import androidx.compose.ui.unit.dp
import com.google.zxing.BarcodeFormat
import com.google.zxing.MultiFormatWriter
import id.minierp.mobile.core.model.Visit
import id.minierp.mobile.core.model.canExit
import id.minierp.mobile.core.ui.*
import org.json.JSONObject

@Composable
fun DetailScreen(vm: OperationsViewModel, state: OperationsState, modifier: Modifier = Modifier) {
    val visit = state.selected ?: return
    val context = LocalContext.current
    Column(modifier.verticalScroll(rememberScrollState()).padding(20.dp), verticalArrangement = Arrangement.spacedBy(20.dp)) {
        Card(colors = CardDefaults.cardColors(containerColor = MaterialTheme.colorScheme.primaryContainer)) {
            Column(Modifier.fillMaxWidth().padding(24.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
                Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween, verticalAlignment = Alignment.CenterVertically) { Text(visit.queue_number, style = MaterialTheme.typography.titleMedium); IconButton(onClick = { vm.select(visit.id) }, enabled = !state.busy) { Icon(Icons.Outlined.Refresh, "Perbarui status") } }
                Text(formatPlate(visit.vehicle.plate), style = MaterialTheme.typography.headlineLarge)
                Text(visit.driver_name, style = MaterialTheme.typography.titleMedium)
                Text(visit.expedition.name, style = MaterialTheme.typography.bodyMedium)
                TextButton(onClick = { context.startActivity(Intent(Intent.ACTION_DIAL, Uri.parse("tel:${visit.phone}"))) }) {
                    Icon(Icons.Outlined.Phone, null)
                    Spacer(Modifier.width(8.dp))
                    Text("Kontak supir: ${visit.phone}")
                }
                StatusPill(visit.status)
            }
        }
        if (visit.cancellation == null) FormSection("Progres kunjungan") {
            ProgressStep("Registrasi", true)
            ProgressStep("Antri muat", visit.status != "registered")
            ProgressStep("Proses muat", visit.status !in listOf("registered", "queued"))
            ProgressStep("Selesai muat", visit.status in listOf("loaded", "weighed", "waiting_exit", "exited"))
            ProgressStep("Timbang isi", visit.weighing?.loaded_weight != null)
            ProgressStep("Parkir · urus surat jalan", visit.status in listOf("waiting_exit", "exited"))
            ProgressStep("Kendaraan keluar", visit.gate_out != null)
        }
        FormSection("QR kendaraan tetap", "Gunakan QR yang sama pada kunjungan berikutnya.") { QRCode(JSONObject().put(if (visit.vehicle.qr_code != null) "vehicle_id" else "id", visit.vehicle.qr_code ?: visit.id).toString()) }
        visit.gate_entry?.let { FormSection("Kendaraan masuk") { InfoRow("Satpam", it.user_name); InfoRow("Waktu", it.created_at) } }
        IdentityManagementMenu(vm,state,"visits",visit.id)
        CancellationSection(vm, state, visit)
        FormSection("Data muatan", "${visit.loads.orEmpty().size} jenis muatan") {
            InfoRow("Tipe mobil", visit.vehicle_type_name_at_load?.takeIf { it.isNotBlank() } ?: "Belum dipilih", Icons.Outlined.LocalShipping)
            if (visit.loads.isNullOrEmpty()) Text("Belum ada muatan yang dicatat.", color = MaterialTheme.colorScheme.onSurfaceVariant)
            visit.loads.orEmpty().forEach { load -> InfoRow(load.item.name, "${load.qty} ${load.unit} · acuan ${load.unit_weight_kg?.let { "$it kg/${load.unit}" } ?: "belum tersedia"}", Icons.Outlined.Inventory2) }
        }
        WeightComparisonSection(visit.weight_comparison)
        visit.weighing?.let { weighing -> FormSection(if (visit.cancellation != null) "Timbang sebelum pembatalan" else "Hasil timbang") {
            InfoRow("Berat kosong", weighing.empty_weight?.let { "$it kg" } ?: "Belum dicatat")
            InfoRow("Berat isi", weighing.loaded_weight?.let { "$it kg" } ?: "Belum ditimbang")
            HorizontalDivider()
            InfoRow("Netto", weighing.net_weight?.let { "$it kg" } ?: "Belum tersedia", Icons.Outlined.Scale)
        } }
        if (visit.status == "queued" && state.can("loads.start")) Button(onClick = { vm.action("start") }, enabled = !state.busy, modifier = Modifier.fillMaxWidth().heightIn(min = 52.dp)) { Icon(Icons.Outlined.Inventory2, null); Spacer(Modifier.width(8.dp)); Text("Mulai muat") }
        if (visit.status == "loading") WarehouseForm(vm, state)
        if (state.can("weighings.create") && visit.status in listOf("queued", "loading") && visit.weighing?.empty_weight == null) EmptyWeighForm(vm, state.busy)
        if (state.can("weighings.create") && visit.status == "loaded") WeighForm(vm, state.busy, visit.weighing?.empty_weight, visit.weight_comparison?.expected_net_weight)
        if (state.can("gate_out.create")) GateSection(vm, state, visit)
        visit.gate_out?.let { FormSection("Riwayat keluar") { InfoRow("Waktu", it.created_at); InfoRow("Satpam", it.user_name, Icons.Outlined.VerifiedUser) } }
    }
}

@Composable
private fun ProgressStep(label: String, complete: Boolean) {
    Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
        Icon(if (complete) Icons.Outlined.CheckCircle else Icons.Outlined.RadioButtonUnchecked, null, tint = if (complete) MaterialTheme.colorScheme.primary else MaterialTheme.colorScheme.outline)
        Text(label, Modifier.weight(1f), style = MaterialTheme.typography.bodyMedium)
        Text(if (complete) "Selesai" else "Menunggu", style = MaterialTheme.typography.labelMedium, color = MaterialTheme.colorScheme.onSurfaceVariant)
    }
}

@Composable
private fun GateSection(vm: OperationsViewModel, state: OperationsState, visit: Visit) {
    val ready = visit.canExit()
    val exited = visit.status == "exited"
    val colors = MaterialTheme.colorScheme
    Card(colors = CardDefaults.cardColors(containerColor = if (ready || exited) colors.primaryContainer else colors.errorContainer, contentColor = if (ready || exited) colors.onPrimaryContainer else colors.onErrorContainer)) {
        Column(Modifier.fillMaxWidth().padding(24.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
            Icon(if (ready || exited) Icons.Outlined.VerifiedUser else Icons.Outlined.ErrorOutline, null, Modifier.size(32.dp))
            Text(if (ready) "IZIN KELUAR" else if (exited) "SUDAH KELUAR" else "BELUM BOLEH KELUAR", style = MaterialTheme.typography.titleLarge)
            Text(if (visit.cancellation != null) (if (ready) "Pembatalan tercatat. Kendaraan boleh keluar tanpa muatan." else if (exited) "Kendaraan batal sudah keluar." else "Satpam perlu menetapkan pembatalan dan memastikan kendaraan kosong.") else if (ready) "Registrasi, muatan, dan timbang sudah lengkap." else if (exited) "Kendaraan sudah tercatat keluar dari area." else "Selesaikan proses muat dan timbang sebelum kendaraan keluar.", style = MaterialTheme.typography.bodyMedium)
        }
    }
    var confirm by remember { mutableStateOf(false) }
    if (!exited) Button(onClick = { confirm = true }, enabled = ready && !state.busy, modifier = Modifier.fillMaxWidth().heightIn(min = 52.dp)) { Text("Catat kendaraan keluar") }
    if (confirm) AlertDialog(onDismissRequest = { confirm = false }, title = { Text("Catat kendaraan keluar?") }, text = { Text("${formatPlate(visit.vehicle.plate)} · ${visit.driver_name}") }, confirmButton = { TextButton(onClick = { confirm = false; vm.action("exit") }) { Text("Ya, keluar") } }, dismissButton = { TextButton(onClick = { confirm = false }) { Text("Batal") } })
}

@Composable
internal fun QRCode(payload: String) {
    val bitmap = remember(payload) {
        val matrix = MultiFormatWriter().encode(payload, BarcodeFormat.QR_CODE, 400, 400)
        Bitmap.createBitmap(400, 400, Bitmap.Config.ARGB_8888).apply {
            for (y in 0 until 400) for (x in 0 until 400) setPixel(x, y, if (matrix[x, y]) android.graphics.Color.BLACK else android.graphics.Color.WHITE)
        }
    }
    Box(Modifier.fillMaxWidth(), contentAlignment = Alignment.Center) {
        Image(bitmap.asImageBitmap(), contentDescription = "QR kendaraan tetap", modifier = Modifier.sizeIn(maxWidth = 240.dp, maxHeight = 240.dp).aspectRatio(1f).background(Color.White))
    }
}
