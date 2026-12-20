package id.minierp.mobile.feature

import id.minierp.mobile.core.model.formatPlate

import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.outlined.*
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.unit.dp
import com.google.mlkit.vision.barcode.common.Barcode
import com.google.mlkit.vision.codescanner.GmsBarcodeScannerOptions
import com.google.mlkit.vision.codescanner.GmsBarcodeScanning
import id.minierp.mobile.core.ui.*
import kotlinx.coroutines.delay
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.compose.LocalLifecycleOwner
import androidx.lifecycle.repeatOnLifecycle
import id.minierp.mobile.core.model.statusLabels

@Composable
fun QueueScreen(vm: OperationsViewModel, state: OperationsState, modifier: Modifier = Modifier) {
    var q by rememberSaveable { mutableStateOf("") }
    var rawID by rememberSaveable { mutableStateOf("") }
    var manual by rememberSaveable { mutableStateOf(false) }
    val context = LocalContext.current
    val lifecycle = LocalLifecycleOwner.current.lifecycle
    var statusIndex by rememberSaveable { mutableStateOf(0L) }
    var sortIndex by rememberSaveable { mutableStateOf(0L) }
    val statuses = listOf<String?>(null) + statusLabels.keys.toList()
    val sorts = listOf("created_at" to "desc", "created_at" to "asc", "plate" to "asc", "queue_number" to "asc")
    LaunchedEffect(q, statusIndex, sortIndex) {
        delay(350)
        vm.refresh(q, 1, statuses[statusIndex.toInt()], sorts[sortIndex.toInt()].first, sorts[sortIndex.toInt()].second)
    }
    LaunchedEffect(lifecycle) {
        lifecycle.repeatOnLifecycle(Lifecycle.State.RESUMED) {
            while (true) { delay(10000); vm.refresh() }
        }
    }
    LazyColumn(modifier, contentPadding = PaddingValues(20.dp), verticalArrangement = Arrangement.spacedBy(16.dp)) {
        item {
            Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
                Text("Halo, ${state.user?.name?.substringBefore(' ').orEmpty()}", style = MaterialTheme.typography.headlineMedium)
                Text("Pantau kendaraan dan lanjutkan prosesnya.", color = MaterialTheme.colorScheme.onSurfaceVariant, style = MaterialTheme.typography.bodyMedium)
            }
        }
        item {
            Card(colors = CardDefaults.cardColors(containerColor = MaterialTheme.colorScheme.primaryContainer)) {
                Row(Modifier.fillMaxWidth().padding(20.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.SpaceBetween) {
                    Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
                        Text(if (q.isBlank()) "Kendaraan terdaftar" else "Hasil pencarian", style = MaterialTheme.typography.labelLarge)
                        Text("${state.total}", style = MaterialTheme.typography.headlineLarge)
                    }
                    Icon(Icons.Outlined.LocalShipping, null, Modifier.size(48.dp), tint = MaterialTheme.colorScheme.onPrimaryContainer)
                }
            }
        }
        item {
            Row(horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                Button(onClick = {
                    val options = GmsBarcodeScannerOptions.Builder().setBarcodeFormats(Barcode.FORMAT_QR_CODE).enableAutoZoom().build()
                    GmsBarcodeScanning.getClient(context, options).startScan().addOnSuccessListener { it.rawValue?.let(vm::scan) }.addOnFailureListener { vm.error("Scan gagal. Coba lagi atau cari nopol.") }
                }, enabled = !state.busy, modifier = Modifier.weight(1f).heightIn(min = 52.dp)) { Icon(Icons.Outlined.QrCodeScanner, null); Spacer(Modifier.width(8.dp)); Text("Scan QR") }
                OutlinedIconButton(onClick = { vm.refresh(q, state.page, forceCatalog = true) }, enabled = !state.busy, modifier = Modifier.size(52.dp)) { Icon(Icons.Outlined.Refresh, "Segarkan antrian") }
            }
            TextButton(onClick = { manual = !manual }) { Text(if (manual) "Tutup input ID" else "Masukkan ID secara manual") }
        }
        if (manual) item {
            FormSection("ID kunjungan", "Alternatif jika QR tidak dapat dipindai.") {
                Field("ID dari QR", rawID, enabled = !state.busy) { rawID = it }
                FilledTonalButton(onClick = { vm.scan(rawID.trim()) }, enabled = !state.busy && rawID.isNotBlank(), modifier = Modifier.fillMaxWidth()) { Text("Buka kendaraan") }
            }
        }
        item { Field("Cari nomor polisi", q, icon = Icons.Outlined.Search) { q = it } }
        item {
            Choice("Filter status", statuses.mapIndexed { index, key -> index.toLong() to (statusLabels[key] ?: "Semua status") }, statusIndex, enabled = !state.busy) { statusIndex = it }
            Spacer(Modifier.height(12.dp))
            Choice("Urutkan", listOf(0L to "Terbaru", 1L to "Terlama", 2L to "Nomor polisi A–Z", 3L to "Nomor antrian"), sortIndex, enabled = !state.busy) { sortIndex = it }
            Text("Diperbarui setiap 10 detik saat halaman aktif.", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant, modifier = Modifier.padding(top = 8.dp))
        }
        item { Text("Antrian kendaraan", style = MaterialTheme.typography.titleLarge) }
        if (state.visits.isEmpty() && !state.busy) item {
            FormSection("Belum ada kendaraan", if (q.isBlank()) "Kendaraan terdaftar akan tampil di sini." else "Coba nomor polisi atau kata kunci lain.") {
                Icon(Icons.Outlined.LocalShipping, null, Modifier.size(32.dp), tint = MaterialTheme.colorScheme.onSurfaceVariant)
            }
        }
        items(state.visits, key = { it.id }) { visit ->
            Card(onClick = { vm.select(visit.id) }, enabled = !state.busy, modifier = Modifier.fillMaxWidth(), colors = CardDefaults.cardColors(containerColor = MaterialTheme.colorScheme.surfaceContainerLowest)) {
                Column(Modifier.padding(20.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
                    Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween, verticalAlignment = Alignment.CenterVertically) { Text(visit.queue_number, style = MaterialTheme.typography.labelLarge, color = MaterialTheme.colorScheme.primary); StatusPill(visit.status) }
                    Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically) {
                        Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(4.dp)) { Text(formatPlate(visit.vehicle.plate), style = MaterialTheme.typography.titleLarge); Text(visit.driver_name, style = MaterialTheme.typography.bodyMedium); Text(visit.expedition.name, style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant) }
                        Icon(Icons.Outlined.ChevronRight, null, tint = MaterialTheme.colorScheme.onSurfaceVariant)
                    }
                }
            }
        }
        item {
            Column(horizontalAlignment = Alignment.CenterHorizontally, verticalArrangement = Arrangement.spacedBy(8.dp), modifier = Modifier.fillMaxWidth()) {
                Text("Halaman ${state.page}", style = MaterialTheme.typography.labelMedium, color = MaterialTheme.colorScheme.onSurfaceVariant)
                Row(horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                    OutlinedButton(onClick = { vm.refresh(q, state.page - 1) }, enabled = !state.busy && state.page > 1, modifier = Modifier.weight(1f)) { Text("Sebelumnya") }
                    OutlinedButton(onClick = { vm.refresh(q, state.page + 1) }, enabled = !state.busy && state.page * 50 < state.total, modifier = Modifier.weight(1f)) { Text("Berikutnya") }
                }
            }
        }
    }
}
