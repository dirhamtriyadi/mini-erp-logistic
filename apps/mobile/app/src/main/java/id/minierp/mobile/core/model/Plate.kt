package id.minierp.mobile.core.model

import java.util.Locale

private val separators = Regex("[\\s-]")
private val readablePlate = Regex("^([A-Z]{1,2})([0-9]{1,4})([A-Z]{0,3})$")

fun normalizePlate(value: String): String = value.replace(separators, "").uppercase(Locale.ROOT)

fun formatPlate(value: String): String {
    val match = readablePlate.matchEntire(normalizePlate(value))
    return match?.groupValues?.drop(1)?.filter { it.isNotEmpty() }?.joinToString("-")
        ?: value.trim().uppercase(Locale.ROOT)
}
