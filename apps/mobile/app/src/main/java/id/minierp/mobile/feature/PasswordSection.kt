package id.minierp.mobile.feature

import androidx.compose.foundation.layout.*
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.input.PasswordVisualTransformation
import androidx.compose.ui.unit.dp
import id.minierp.mobile.core.ui.FormSection
import id.minierp.mobile.core.ui.OperationsViewModel

@Composable
fun PasswordSection(vm: OperationsViewModel, busy: Boolean) {
    var current by remember { mutableStateOf("") }
    var password by remember { mutableStateOf("") }
    var confirmation by remember { mutableStateOf("") }
    FormSection("Ganti password", "Minimal 8 karakter, maksimal 72 byte. Setelah disimpan, semua sesi lama berakhir.") {
        listOf(Triple("Password saat ini", current, { value: String -> current = value }), Triple("Password baru", password, { value: String -> password = value }), Triple("Ulangi password baru", confirmation, { value: String -> confirmation = value })).forEach { (label, value, change) ->
            OutlinedTextField(value = value, onValueChange = change, label = { Text(label) }, singleLine = true, enabled = !busy, visualTransformation = PasswordVisualTransformation(), keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Password), modifier = Modifier.fillMaxWidth())
        }
        if (confirmation.isNotEmpty() && password != confirmation) Text("Konfirmasi password belum sama.", color = MaterialTheme.colorScheme.error)
        OutlinedButton(onClick = { vm.changePassword(current, password) }, enabled = !busy && current.isNotEmpty() && password.codePointCount(0, password.length) >= 8 && password.toByteArray(Charsets.UTF_8).size <= 72 && password == confirmation, modifier = Modifier.fillMaxWidth().heightIn(min = 52.dp)) { Text("Simpan password baru") }
    }
}
