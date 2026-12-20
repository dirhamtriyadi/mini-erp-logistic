package id.minierp.mobile.feature

import androidx.compose.ui.focus.onFocusChanged
import id.minierp.mobile.core.model.formatPlate
import id.minierp.mobile.core.model.normalizePlate

import androidx.compose.foundation.layout.*
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.outlined.*
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.unit.dp
import id.minierp.mobile.core.ui.*

internal fun number(value: String): Double? = value.trim().replace(',', '.').toDoubleOrNull()?.takeIf { it.isFinite() && it > 0 && it < 1e11 && kotlin.math.abs(it * 1000 - kotlin.math.round(it * 1000)) < 0.01 }

@Composable
fun Registration(vm: OperationsViewModel, state: OperationsState) {
    var plate by rememberSaveable { mutableStateOf("") }
    var name by rememberSaveable { mutableStateOf("") }
    var phone by rememberSaveable { mutableStateOf(state.user?.phone.orEmpty()) }
    var expedition by rememberSaveable { mutableStateOf<Long?>(null) }
    FormSection("Daftarkan kendaraan", "Dapatkan QR tetap. Antrian dibuat setelah satpam mengonfirmasi masuk.") {
        Field("Nomor polisi (AA-1234-BCD)", plate, modifier = Modifier.onFocusChanged { if (!it.isFocused) plate = formatPlate(plate) }, icon = Icons.Outlined.LocalShipping, enabled = !state.busy) { plate = it.uppercase() }
        Field("Nama supir", name, icon = Icons.Outlined.PersonOutline, enabled = !state.busy) { name = it }
        Field("Nomor kontak supir", phone, keyboard = KeyboardType.Phone, enabled = !state.busy && state.user?.driver_session_id == null) { phone = it }
        Choice("Ekspedisi", state.expeditions.map { it.id to it.name }, expedition, enabled = !state.busy) { expedition = it }
        TextButton(onClick = { vm.refresh(forceCatalog = true) }, enabled = !state.busy) { Text("Perbarui daftar ekspedisi") }
        if (state.expeditions.isEmpty()) Text("Daftar ekspedisi belum tersedia. Hubungi administrator atau segarkan data.", style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.onSurfaceVariant)
        Button(onClick = { expedition?.let { vm.register(plate.trim(), name.trim(), it, phone.trim()) } }, enabled = !state.busy && Regex("^[A-Z0-9]{3,12}$").matches(normalizePlate(plate)) && name.trim().length >= 2 && expedition != null && phone.trim().length >= 8, modifier = Modifier.fillMaxWidth().heightIn(min = 52.dp)) { Text("Daftar & buat QR tetap") }
    }
}

@Composable
fun WarehouseForm(vm: OperationsViewModel, state: OperationsState) {
    var item by rememberSaveable { mutableStateOf<Long?>(null) }
    var qty by rememberSaveable { mutableStateOf("") }
    var load by rememberSaveable { mutableStateOf<Long?>(null) }
    var revised by rememberSaveable { mutableStateOf("") }
    var reason by rememberSaveable { mutableStateOf("") }
    val loads = state.selected?.loads.orEmpty()
    if (state.can("loads.add")) FormSection("Tambah muatan", "Pilih barang dan masukkan jumlah yang dimuat.") {
        Choice("Barang", state.items.map { it.id to it.name }, item, enabled = !state.busy) { item = it }
        item?.let {id-> val chosen=state.items.find{it.id==id};Text("Berat acuan: ${chosen?.unit_weight_kg?.let { "$it kg/${chosen.unit}" } ?: "belum diisi"}") }
        Field("Qty", qty, keyboard = KeyboardType.Decimal, icon = Icons.Outlined.Inventory2, enabled = !state.busy) { qty = it }
        Text("Satuan: ${state.items.find { it.id == item }?.unit ?: "Pilih barang terlebih dahulu"}", style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.onSurfaceVariant)
        Button(onClick = { val value = number(qty); if (value != null && item != null) vm.action("loads", mapOf("item_id" to item!!, "qty" to value)) }, enabled = !state.busy && item != null && number(qty) != null, modifier = Modifier.fillMaxWidth().heightIn(min = 52.dp)) { Text("Simpan muatan") }
    }
    if (loads.isNotEmpty() && state.can("loads.revise")) FormSection("Revisi jumlah", "Setiap perubahan jumlah dicatat beserta alasannya.") {
        Choice("Muatan", loads.map { it.id to it.item.name }, load, enabled = !state.busy) { load = it }
        Field("Qty baru", revised, keyboard = KeyboardType.Decimal, enabled = !state.busy) { revised = it }
        Field("Alasan revisi", reason, enabled = !state.busy) { reason = it }
        OutlinedButton(onClick = { val value = number(revised); if (load != null && value != null) vm.revise(load!!, value, reason.trim()) }, enabled = !state.busy && load != null && number(revised) != null && reason.trim().length >= 3, modifier = Modifier.fillMaxWidth().heightIn(min = 52.dp)) { Text("Simpan revisi") }
    }
    if (loads.isNotEmpty() && state.can("loads.complete")) {
        var confirm by remember { mutableStateOf(false) }
        Button(onClick = { confirm = true }, enabled = !state.busy, modifier = Modifier.fillMaxWidth().heightIn(min = 52.dp)) { Icon(Icons.Outlined.CheckCircleOutline, null); Spacer(Modifier.width(8.dp)); Text("Selesai muat") }
        if (confirm) AlertDialog(onDismissRequest = { confirm = false }, title = { Text("Selesaikan muatan?") }, text = { Text("Pastikan seluruh jumlah sudah benar. Qty tidak dapat direvisi setelah muatan diselesaikan.") }, confirmButton = { TextButton(onClick = { confirm = false; vm.action("complete") }) { Text("Selesai muat") } }, dismissButton = { TextButton(onClick = { confirm = false }) { Text("Batal") } })
    }
}

@Composable
fun WeighForm(vm: OperationsViewModel, busy: Boolean, expected:Double?=null) {
    var empty by rememberSaveable { mutableStateOf("") }
    var loaded by rememberSaveable { mutableStateOf("") }
    val a = number(empty)
    val b = number(loaded)
    val valid = a != null && b != null && b > a
    FormSection("Hasil penimbangan", "Gunakan kilogram (kg) untuk kedua pengukuran.") {
        Field("Berat kosong (kg)", empty, keyboard = KeyboardType.Decimal, icon = Icons.Outlined.Scale, enabled = !busy) { empty = it }
        Field("Berat isi (kg)", loaded, keyboard = KeyboardType.Decimal, icon = Icons.Outlined.Scale, enabled = !busy) { loaded = it }
        Surface(color = MaterialTheme.colorScheme.primaryContainer, shape = MaterialTheme.shapes.medium, modifier = Modifier.fillMaxWidth()) {
            Column(Modifier.padding(20.dp), verticalArrangement = Arrangement.spacedBy(4.dp)) { Text("Berat netto", style = MaterialTheme.typography.labelLarge); Text(if (valid) "${java.math.BigDecimal.valueOf(b!!).subtract(java.math.BigDecimal.valueOf(a!!)).stripTrailingZeros().toPlainString()} kg" else "—", style = MaterialTheme.typography.headlineMedium) }
        }
        if(expected!=null) {Text("Netto seharusnya: ${weightKG(expected)}");if(valid)Text(weightDifference(kotlin.math.round((b!!-a!!-expected)*1000)/1000))}
        if (a != null && b != null && b <= a) Text("Berat isi harus lebih besar dari berat kosong.", color = MaterialTheme.colorScheme.error, style = MaterialTheme.typography.bodyMedium)
        Button(onClick = { if (valid) vm.action("weigh", mapOf("empty_weight" to a!!, "loaded_weight" to b!!)) }, enabled = !busy && valid, modifier = Modifier.fillMaxWidth().heightIn(min = 52.dp)) { Text("Simpan timbang") }
    }
}
