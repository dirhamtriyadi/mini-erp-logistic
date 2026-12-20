package id.minierp.mobile.feature

import id.minierp.mobile.core.model.formatPlate

import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.outlined.*
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.unit.dp
import com.google.mlkit.vision.codescanner.GmsBarcodeScanning
import id.minierp.mobile.core.model.statusLabels
import id.minierp.mobile.core.ui.*
import org.json.JSONObject

@Composable
fun VehicleRegistryScreen(vm: OperationsViewModel, state: OperationsState, modifier: Modifier) {
    var query by rememberSaveable { mutableStateOf("") }
    val context = LocalContext.current
    LaunchedEffect(Unit) { vm.searchVehicles() }
    Column(modifier.verticalScroll(rememberScrollState()).padding(20.dp), verticalArrangement = Arrangement.spacedBy(16.dp)) {
        Text("Kendaraan & QR", style = MaterialTheme.typography.headlineMedium)
        FormSection("Temukan kendaraan", "QR tetap digunakan untuk masuk dan keluar.") {
            Field("Cari nopol / supir", query, enabled = !state.busy) { query = it }
            Button(onClick = { vm.searchVehicles(query) }, enabled = !state.busy, modifier = Modifier.fillMaxWidth()) { Text("Cari kendaraan") }
            OutlinedButton(onClick = { GmsBarcodeScanning.getClient(context).startScan().addOnSuccessListener { it.rawValue?.let(vm::scan) }.addOnFailureListener { vm.error(it.message ?: "Scanner tidak tersedia") } }, enabled = !state.busy, modifier = Modifier.fillMaxWidth()) { Icon(Icons.Outlined.QrCodeScanner, null); Text("Scan QR") }
        }
        state.vehicles.forEachIndexed { index, v ->
            OutlinedCard(onClick = { vm.selectVehicle(v.qr_code) }, enabled = !state.busy, modifier = Modifier.fillMaxWidth()) {
                Column(Modifier.padding(20.dp), verticalArrangement = Arrangement.spacedBy(6.dp)) {
                    Text("${(state.vehiclePage-1)*50+index+1}. ${formatPlate(v.plate)}", style = MaterialTheme.typography.titleMedium)
                    Text(v.driver_name); Text(v.expedition?.name ?: "—", style = MaterialTheme.typography.bodySmall)
                }
            }
        }
        if (state.vehicles.isEmpty()) Text("Belum ada kendaraan. Supir hanya melihat kendaraan dari sesi pendaftarannya; petugas dapat mencari kendaraan yang sudah terdaftar.")
        Text("Halaman ${state.vehiclePage} · ${state.vehicleTotal} kendaraan")
        Row(horizontalArrangement = Arrangement.spacedBy(12.dp)) {
            OutlinedButton(onClick = { vm.searchVehicles(query, state.vehiclePage-1) }, enabled = !state.busy && state.vehiclePage>1) { Text("Sebelumnya") }
            OutlinedButton(onClick = { vm.searchVehicles(query, state.vehiclePage+1) }, enabled = !state.busy && state.vehiclePage*50<state.vehicleTotal) { Text("Berikutnya") }
        }
    }
}

@Composable
fun VehicleScreen(vm: OperationsViewModel, state: OperationsState, modifier: Modifier) {
    val lookup = state.selectedVehicle ?: return
    val vehicle = lookup.vehicle
    var name by rememberSaveable(vehicle.qr_code) { mutableStateOf(vehicle.driver_name) }
    var phone by rememberSaveable(vehicle.qr_code) { mutableStateOf(vehicle.phone) }
    var expedition by rememberSaveable(vehicle.qr_code) { mutableStateOf(vehicle.expedition_id) }
    var confirm by remember { mutableStateOf(false) }
    Column(modifier.verticalScroll(rememberScrollState()).padding(20.dp), verticalArrangement = Arrangement.spacedBy(20.dp)) {
        Text(formatPlate(vehicle.plate), style = MaterialTheme.typography.headlineLarge)
        Text("${vehicle.driver_name} · ${vehicle.expedition?.name ?: "—"}")
        IdentityManagementMenu(vm,state,"vehicles",vehicle.qr_code)
        FormSection("QR kendaraan tetap", "Simpan QR untuk kunjungan berikutnya. QR bukan izin keluar.") { QRCode(JSONObject().put("vehicle_id", vehicle.qr_code).toString()) }
        OutlinedButton(onClick = { vm.selectVehicle(vehicle.qr_code) }, enabled = !state.busy, modifier = Modifier.fillMaxWidth()) { Text("Perbarui status") }
        val active = lookup.active_visit
        if (active != null) FormSection("Kunjungan aktif · ${active.queue_number}", statusLabels[active.status].orEmpty()) {
            Button(onClick = { vm.select(active.id) }, enabled = !state.busy, modifier = Modifier.fillMaxWidth()) { Text("Buka proses / konfirmasi keluar") }
        } else if (state.can("gate_in.create")) FormSection("Konfirmasi masuk", "Pastikan kendaraan hadir. Cocokkan supir dan kontak; identitas kunjungan lama tetap tersimpan.") {
            Field("Nama supir", name, enabled = !state.busy) { name = it }
            Field("Nomor kontak", phone, keyboard = KeyboardType.Phone, enabled = !state.busy) { phone = it }
            Choice("Ekspedisi", state.expeditions.map { it.id to it.name }, expedition, enabled = !state.busy) { expedition = it }
            TextButton(onClick = { vm.refresh(forceCatalog = true) }, enabled = !state.busy) { Text("Perbarui ekspedisi") }
            Button(onClick = { confirm = true }, enabled = !state.busy && name.trim().length>=2 && phone.trim().length>=8 && expedition!=null, modifier = Modifier.fillMaxWidth().heightIn(min=52.dp)) { Text("Konfirmasi masuk & buat antrian") }
        } else Text("Tidak ada kunjungan aktif. Tunjukkan QR kepada satpam untuk konfirmasi masuk.")
    }
    if (confirm) AlertDialog(onDismissRequest = { if (!state.busy) confirm = false }, title = { Text("Catat kendaraan masuk?") }, text = { Text("${formatPlate(vehicle.plate)} · $name. Antrian, waktu masuk, dan nama satpam akan dicatat.") }, confirmButton = { TextButton(enabled = !state.busy, onClick = { confirm = false; expedition?.let { vm.enterVehicle(name.trim(), phone.trim(), it) } }) { Text("Ya, masuk") } }, dismissButton = { TextButton(onClick = { confirm = false }) { Text("Batal") } })
}
