package id.minierp.mobile.feature

import androidx.activity.compose.BackHandler
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.outlined.ArrowBack
import androidx.compose.material.icons.outlined.*
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewmodel.compose.viewModel
import id.minierp.mobile.core.ui.*
import id.minierp.mobile.core.ui.theme.ThemeMode

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun OperationsScreen(themeMode: ThemeMode, onThemeChange: (ThemeMode) -> Unit, vm: OperationsViewModel = viewModel()) {
    val state by vm.state.collectAsStateWithLifecycle()
    val user = state.user
    val canRegister = state.can("vehicles.manage") || (state.can("visits.create") && !user?.phone.isNullOrBlank())
    val canVehicles = listOf("vehicles.read", "vehicles.manage", "gate_in.create", "visits.read.own").any { state.can(it) }
    val canTrash=state.can("trash.read") && listOf("vehicles","visits").any{r->listOf("delete","restore","purge").any{state.can("$r.$it")}}
    val detailOpen = state.selected != null || state.selectedVehicle != null
    val canRead = state.can("visits.read") || state.can("visits.read.own")
    var destination by rememberSaveable(user?.user_id, user?.driver_session_id) { mutableStateOf(if (!user?.driver_session_id.isNullOrBlank() && canRegister) "register" else if (canRead) "queue" else if (canRegister) "register" else "account") }
    val current = if (destination == "queue" && !canRead || destination == "register" && !canRegister) "account" else destination
    val snackbars = remember { SnackbarHostState() }
    LaunchedEffect(state.error, state.message) { (state.error ?: state.message)?.let { snackbars.showSnackbar(it, withDismissAction = true) } }
    BackHandler(enabled = detailOpen) { if (!state.busy) vm.back() }
    BackHandler(enabled = user != null && !detailOpen && current != "queue" && canRead) { destination = "queue" }
    Scaffold(
        containerColor = MaterialTheme.colorScheme.background,
        topBar = {
            Column {
                TopAppBar(title = { Column { Text(if (detailOpen) "Detail kendaraan" else "Mini ERP", style = MaterialTheme.typography.titleLarge); Text("Operasional logistik", style = MaterialTheme.typography.labelMedium, color = MaterialTheme.colorScheme.onSurfaceVariant) } },
                    navigationIcon = {
                        if (detailOpen) IconButton(onClick = vm::back, enabled = !state.busy) { Icon(Icons.AutoMirrored.Outlined.ArrowBack, "Kembali") }
                        else Surface(Modifier.padding(start = 16.dp, end = 8.dp).size(40.dp), shape = MaterialTheme.shapes.small, color = MaterialTheme.colorScheme.primaryContainer) { Box(contentAlignment = Alignment.Center) { Icon(Icons.Outlined.LocalShipping, null, tint = MaterialTheme.colorScheme.onPrimaryContainer) } }
                    }, actions = { ThemeMenu(themeMode, onThemeChange) }, colors = TopAppBarDefaults.topAppBarColors(containerColor = MaterialTheme.colorScheme.background))
                if (state.busy) LinearProgressIndicator(Modifier.fillMaxWidth())
            }
        },
        bottomBar = {
            if (user != null && !detailOpen) NavigationBar(containerColor = MaterialTheme.colorScheme.surfaceContainerLow) {
                if (canVehicles) NavigationBarItem(selected = current == "vehicles", onClick = { destination = "vehicles" }, icon = { Icon(Icons.Outlined.LocalShipping, null) }, label = { Text("Kendaraan") })
                if (canRead) NavigationBarItem(selected = current == "queue", onClick = { destination = "queue" }, icon = { Icon(Icons.Outlined.Dashboard, null) }, label = { Text("Antrian") })
                if (canRegister) NavigationBarItem(selected = current == "register", onClick = { destination = "register" }, icon = { Icon(Icons.Outlined.AddCircleOutline, null) }, label = { Text("Daftar") })
                if(canTrash) NavigationBarItem(selected=current=="trash",onClick={destination="trash"},icon={Icon(Icons.Outlined.DeleteOutline,null)},label={Text("Sampah")})
                NavigationBarItem(selected = current == "account", onClick = { destination = "account" }, icon = { Icon(Icons.Outlined.PersonOutline, null) }, label = { Text("Akun") })
            }
        },
        snackbarHost = { SnackbarHost(snackbars) },
    ) { padding ->
        val content = Modifier.fillMaxSize().padding(padding).imePadding()
        if (user == null) LoginScreen(vm, state.busy, content)
        else if (state.editing) IdentityEditScreen(vm,state,content)
        else if (state.selected != null) key(state.selected!!.id) { DetailScreen(vm, state, content) }
        else if (state.selectedVehicle != null) key(state.selectedVehicle!!.vehicle.qr_code) { VehicleScreen(vm, state, content) }
        else when (current) {
            "trash" -> ManagementTrashScreen(vm,state,content)
            "vehicles" -> VehicleRegistryScreen(vm, state, content)
            "queue" -> QueueScreen(vm, state, content)
            "register" -> Column(content.verticalScroll(rememberScrollState()).padding(20.dp), verticalArrangement = Arrangement.spacedBy(20.dp)) { Registration(vm, state) }
            else -> AccountScreen(vm, state, themeMode, onThemeChange, content)
        }
    }
}

@Composable
private fun AccountScreen(vm: OperationsViewModel, state: OperationsState, mode: ThemeMode, onThemeChange: (ThemeMode) -> Unit, modifier: Modifier) {
    val user = state.user ?: return
    var confirm by remember { mutableStateOf(false) }
    Column(modifier.verticalScroll(rememberScrollState()).padding(20.dp), verticalArrangement = Arrangement.spacedBy(20.dp)) {
        Text("Akun Anda", style = MaterialTheme.typography.headlineMedium)
        FormSection(user.name, user.roles.joinToString { it.name }.ifBlank { "Akses langsung" }) {
            if (user.phone.isNotBlank()) InfoRow("Nomor HP", user.phone, Icons.Outlined.Phone)
            InfoRow("Akses aktif", "${user.permissions.size} permission", Icons.Outlined.VerifiedUser)
            Text("Menu dan tindakan mengikuti akses yang diberikan administrator.", style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.onSurfaceVariant)
        }
        FormSection("Tampilan", "Pilih tema yang nyaman untuk Anda.") {
            ThemeMode.entries.forEach { option -> Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically) { RadioButton(selected = mode == option, onClick = { onThemeChange(option) }); TextButton(onClick = { onThemeChange(option) }) { Text(option.label) } } }
        }
        if (user.phone.isBlank()) PasswordSection(vm, state.busy)
        OutlinedButton(onClick = { confirm = true }, enabled = !state.busy, modifier = Modifier.fillMaxWidth().heightIn(min = 52.dp)) { Text("Keluar akun") }
    }
    if (confirm) AlertDialog(onDismissRequest = { confirm = false }, title = { Text("Keluar dari akun?") }, text = { Text("Anda perlu login kembali untuk melanjutkan operasional.") }, confirmButton = { TextButton(onClick = { confirm = false; vm.logout() }) { Text("Keluar") } }, dismissButton = { TextButton(onClick = { confirm = false }) { Text("Batal") } })
}
