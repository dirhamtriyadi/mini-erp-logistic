package id.minierp.mobile.core.ui

import androidx.compose.foundation.layout.*
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.outlined.*
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.unit.dp
import id.minierp.mobile.core.model.statusLabels
import id.minierp.mobile.core.ui.theme.ThemeMode

@Composable
fun FormSection(title: String, subtitle: String? = null, content: @Composable ColumnScope.() -> Unit) {
    Card(Modifier.fillMaxWidth(), colors = CardDefaults.cardColors(containerColor = MaterialTheme.colorScheme.surfaceContainerLowest)) {
        Column(Modifier.padding(20.dp), verticalArrangement = Arrangement.spacedBy(16.dp)) {
            Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
                Text(title, style = MaterialTheme.typography.titleLarge)
                subtitle?.let { Text(it, style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.onSurfaceVariant) }
            }
            content()
        }
    }
}

@Composable
fun Field(label: String, value: String, modifier: Modifier = Modifier, keyboard: KeyboardType = KeyboardType.Text, icon: ImageVector? = null, enabled: Boolean = true, onChange: (String) -> Unit) {
    OutlinedTextField(value = value, onValueChange = onChange, label = { Text(label) }, singleLine = true,
        modifier = modifier.fillMaxWidth(), enabled = enabled, shape = MaterialTheme.shapes.small,
        keyboardOptions = KeyboardOptions(keyboardType = keyboard, imeAction = ImeAction.Next),
        leadingIcon = icon?.let { { Icon(it, contentDescription = null) } },
    )
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun Choice(label: String, options: List<Pair<Long, String>>, selected: Long?, enabled: Boolean = true, onChange: (Long) -> Unit) {
    var expanded by remember { mutableStateOf(false) }
    ExposedDropdownMenuBox(expanded = expanded, onExpandedChange = { if (enabled) expanded = it }) {
        OutlinedTextField(value = options.find { it.first == selected }?.second.orEmpty(), onValueChange = {}, readOnly = true,
            label = { Text(label) }, placeholder = { Text("Pilih $label") }, enabled = enabled,
            trailingIcon = { ExposedDropdownMenuDefaults.TrailingIcon(expanded = expanded) }, shape = MaterialTheme.shapes.small,
            modifier = Modifier.menuAnchor(ExposedDropdownMenuAnchorType.PrimaryNotEditable, enabled).fillMaxWidth())
        ExposedDropdownMenu(expanded = expanded, onDismissRequest = { expanded = false }) {
            if (options.isEmpty()) DropdownMenuItem(text = { Text("Belum ada pilihan") }, enabled = false, onClick = {})
            options.forEach { (id, name) -> DropdownMenuItem(text = { Text(name) }, onClick = { onChange(id); expanded = false }) }
        }
    }
}

@Composable
fun StatusPill(status: String) {
    val colors = MaterialTheme.colorScheme
    val background = when (status) { "loading", "loaded" -> colors.tertiaryContainer; "weighed", "waiting_exit", "exited" -> colors.primaryContainer; else -> colors.surfaceContainerHigh }
    val foreground = when (status) { "loading", "loaded" -> colors.onTertiaryContainer; "weighed", "waiting_exit", "exited" -> colors.onPrimaryContainer; else -> colors.onSurfaceVariant }
    Surface(shape = MaterialTheme.shapes.extraLarge, color = background, contentColor = foreground) {
        Text(statusLabels[status] ?: status, Modifier.padding(horizontal = 12.dp, vertical = 6.dp), style = MaterialTheme.typography.labelMedium)
    }
}

@Composable
fun InfoRow(label: String, value: String, icon: ImageVector? = null) {
    Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
        icon?.let { Icon(it, null, tint = MaterialTheme.colorScheme.onSurfaceVariant, modifier = Modifier.size(20.dp)) }
        Text(label, Modifier.weight(1f), style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.onSurfaceVariant)
        Text(value, Modifier.weight(1f), style = MaterialTheme.typography.bodyMedium)
    }
}

@Composable
fun ThemeMenu(mode: ThemeMode, onChange: (ThemeMode) -> Unit) {
    var expanded by remember { mutableStateOf(false) }
    Box {
        IconButton(onClick = { expanded = true }) { Icon(Icons.Outlined.Palette, "Pilih tema") }
        DropdownMenu(expanded = expanded, onDismissRequest = { expanded = false }) {
            ThemeMode.entries.forEach { option -> DropdownMenuItem(text = { Text(option.label) },
                leadingIcon = { Icon(when (option) { ThemeMode.LIGHT -> Icons.Outlined.LightMode; ThemeMode.DARK -> Icons.Outlined.DarkMode; else -> Icons.Outlined.SettingsBrightness }, null) },
                trailingIcon = { if (mode == option) Icon(Icons.Outlined.Check, null) },
                onClick = { onChange(option); expanded = false }) }
        }
    }
}
