package id.minierp.mobile.core.ui.theme

import androidx.compose.foundation.isSystemInDarkTheme
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.*
import androidx.compose.runtime.Composable
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp

enum class ThemeMode(val label: String) { SYSTEM("Ikuti sistem"), LIGHT("Terang"), DARK("Gelap") }

private val LightColors = lightColorScheme(
    primary = Color(0xFF006B5F), onPrimary = Color.White,
    primaryContainer = Color(0xFFB5F2DF), onPrimaryContainer = Color(0xFF002E27),
    secondary = Color(0xFF4A635C), onSecondary = Color.White,
    secondaryContainer = Color(0xFFCCE8DE), onSecondaryContainer = Color(0xFF102E26),
    tertiary = Color(0xFF765A20), tertiaryContainer = Color(0xFFFFE0A0), onTertiaryContainer = Color(0xFF281900),
    background = Color(0xFFF4F7F5), onBackground = Color(0xFF16201C),
    surface = Color(0xFFF8FBF8), onSurface = Color(0xFF16201C),
    surfaceVariant = Color(0xFFDCE6E0), onSurfaceVariant = Color(0xFF404B46),
    surfaceContainerLowest = Color.White, surfaceContainerLow = Color(0xFFF0F5F1),
    surfaceContainer = Color(0xFFEAF0EC), surfaceContainerHigh = Color(0xFFE4EBE7),
    surfaceContainerHighest = Color(0xFFDFE6E2),
    outline = Color(0xFF707C75), outlineVariant = Color(0xFFBFCBC4),
)
private val DarkColors = darkColorScheme(
    primary = Color(0xFF79D8BF), onPrimary = Color(0xFF00382F),
    primaryContainer = Color(0xFF005144), onPrimaryContainer = Color(0xFFB5F2DF),
    secondary = Color(0xFFB0CCC2), onSecondary = Color(0xFF1C352D),
    secondaryContainer = Color(0xFF334D44), onSecondaryContainer = Color(0xFFCCE8DE),
    tertiary = Color(0xFFE9C27A), tertiaryContainer = Color(0xFF594211), onTertiaryContainer = Color(0xFFFFE0A0),
    background = Color(0xFF0E1512), onBackground = Color(0xFFE0E9E3),
    surface = Color(0xFF0E1512), onSurface = Color(0xFFE0E9E3),
    surfaceVariant = Color(0xFF404B46), onSurfaceVariant = Color(0xFFBFCBC4),
    surfaceContainerLowest = Color(0xFF09100D), surfaceContainerLow = Color(0xFF17201B),
    surfaceContainer = Color(0xFF1B241F), surfaceContainerHigh = Color(0xFF263029),
    surfaceContainerHighest = Color(0xFF303A33),
    outline = Color(0xFF89958E), outlineVariant = Color(0xFF404B46),
)
private val AppTypography = Typography(
    displaySmall = TextStyle(fontFamily = FontFamily.SansSerif, fontWeight = FontWeight.SemiBold, fontSize = 34.sp, lineHeight = 40.sp, letterSpacing = (-0.6).sp),
    headlineLarge = TextStyle(fontWeight = FontWeight.SemiBold, fontSize = 32.sp, lineHeight = 38.sp),
    headlineMedium = TextStyle(fontWeight = FontWeight.SemiBold, fontSize = 28.sp, lineHeight = 34.sp),
    titleLarge = TextStyle(fontWeight = FontWeight.SemiBold, fontSize = 22.sp, lineHeight = 28.sp),
    titleMedium = TextStyle(fontWeight = FontWeight.SemiBold, fontSize = 16.sp, lineHeight = 24.sp),
    bodyLarge = TextStyle(fontSize = 16.sp, lineHeight = 24.sp),
    bodyMedium = TextStyle(fontSize = 14.sp, lineHeight = 21.sp),
    labelLarge = TextStyle(fontWeight = FontWeight.SemiBold, fontSize = 14.sp, lineHeight = 20.sp),
)
@Composable
fun MiniErpTheme(dark: Boolean = isSystemInDarkTheme(), content: @Composable () -> Unit) {
    MaterialTheme(
        colorScheme = if (dark) DarkColors else LightColors,
        typography = AppTypography,
        shapes = Shapes(extraSmall = RoundedCornerShape(8.dp), small = RoundedCornerShape(12.dp), medium = RoundedCornerShape(16.dp), large = RoundedCornerShape(24.dp), extraLarge = RoundedCornerShape(28.dp)),
        content = content,
    )
}
