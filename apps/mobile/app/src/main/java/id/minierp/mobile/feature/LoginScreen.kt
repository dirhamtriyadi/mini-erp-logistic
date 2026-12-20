package id.minierp.mobile.feature

import androidx.compose.foundation.layout.*
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.outlined.*
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.input.PasswordVisualTransformation
import androidx.compose.ui.text.input.VisualTransformation
import androidx.compose.ui.unit.dp
import id.minierp.mobile.core.ui.*

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun LoginScreen(vm: OperationsViewModel, busy: Boolean, modifier: Modifier = Modifier) {
    var driver by rememberSaveable { mutableStateOf(true) }
    var phone by rememberSaveable { mutableStateOf("") }
    val normalizedPhone = phone.trim().replace(" ", "").replace("-", "").let {
        when { it.startsWith("0") -> "+62" + it.drop(1); it.startsWith("62") -> "+" + it; else -> it }
    }
    val validPhone = Regex("^\\+[1-9][0-9]{7,14}$").matches(normalizedPhone)
    var username by rememberSaveable { mutableStateOf("") }
    var password by remember { mutableStateOf("") }
    var visible by rememberSaveable { mutableStateOf(false) }
    Column(modifier.verticalScroll(rememberScrollState()).padding(24.dp), verticalArrangement = Arrangement.spacedBy(24.dp)) {
        Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
            Text("SELAMAT DATANG", style = MaterialTheme.typography.labelLarge, color = MaterialTheme.colorScheme.primary)
            Text("Operasional\nlebih teratur.", style = MaterialTheme.typography.displaySmall)
            Text("Dari antrian hingga gerbang keluar, semua dalam satu alur.", style = MaterialTheme.typography.bodyLarge, color = MaterialTheme.colorScheme.onSurfaceVariant)
        }
        SingleChoiceSegmentedButtonRow(Modifier.fillMaxWidth()) {
            SegmentedButton(selected = driver, onClick = { driver = true }, enabled = !busy, shape = SegmentedButtonDefaults.itemShape(0, 2)) { Text("Driver") }
            SegmentedButton(selected = !driver, onClick = { driver = false }, enabled = !busy, shape = SegmentedButtonDefaults.itemShape(1, 2)) { Text("Petugas") }
        }
        FormSection(if (driver) "Masuk sebagai driver" else "Masuk sebagai petugas", if (driver) "Isi nomor HP yang dapat dihubungi satpam. Tidak perlu kode OTP." else "Gunakan akun yang diberikan administrator.") {
            if (driver) {
                Field("Nomor HP (08… / +628…)", phone, keyboard = KeyboardType.Phone, icon = Icons.Outlined.Phone, enabled = !busy) { phone = it }
                Button(onClick = { vm.driverContact(normalizedPhone) }, enabled = !busy && validPhone, modifier = Modifier.fillMaxWidth().heightIn(min = 52.dp)) { Text("Lanjut ke registrasi") }
                Text("Simpan QR kunjungan sebelum keluar dari aplikasi untuk ditunjukkan kepada petugas.", style = MaterialTheme.typography.bodySmall)
            } else {
                Field("Username", username, icon = Icons.Outlined.PersonOutline, enabled = !busy) { username = it }
                OutlinedTextField(value = password, onValueChange = { password = it }, label = { Text("Password") }, enabled = !busy, singleLine = true, modifier = Modifier.fillMaxWidth(), shape = MaterialTheme.shapes.small,
                    keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Password),
                    visualTransformation = if (visible) VisualTransformation.None else PasswordVisualTransformation(),
                    leadingIcon = { Icon(Icons.Outlined.Lock, null) }, trailingIcon = { IconButton(onClick = { visible = !visible }) { Icon(if (visible) Icons.Outlined.VisibilityOff else Icons.Outlined.Visibility, if (visible) "Sembunyikan password" else "Tampilkan password") } })
                Button(onClick = { vm.login(username.trim(), password) }, enabled = !busy && username.isNotBlank() && password.isNotBlank(), modifier = Modifier.fillMaxWidth().heightIn(min = 52.dp)) { Text("Masuk") }
            }
        }
        Text("Akses sesuai peran. Aktivitas tercatat.", style = MaterialTheme.typography.bodySmall, color = MaterialTheme.colorScheme.onSurfaceVariant)
    }
}
