package id.minierp.mobile.feature

import androidx.compose.material3.*
import androidx.compose.runtime.Composable
import id.minierp.mobile.core.model.WeightComparison
import id.minierp.mobile.core.ui.FormSection
import id.minierp.mobile.core.ui.InfoRow
import java.text.NumberFormat
import java.util.Locale
import kotlin.math.abs

internal fun weightKG(value:Double):String=NumberFormat.getNumberInstance(Locale.forLanguageTag("id-ID")).apply{maximumFractionDigits=3}.format(value)+" kg"
internal fun weightDifference(value:Double):String=if(value==0.0)"Sesuai · selisih 0 kg" else "${if(value>0)"Lebih" else "Kurang"} ${weightKG(abs(value))} (${if(value>0)"+" else "−"}${weightKG(abs(value))})"
@Composable
fun WeightComparisonSection(c:WeightComparison?){
 if(c==null)return
 FormSection("Perbandingan netto","Netto seharusnya = total qty × berat acuan per satuan. Selisih = netto timbang − netto seharusnya."){
  if(c.status=="cancelled")Text("Tidak dibandingkan: transaksi dibatalkan.")
  else{
   InfoRow("Netto seharusnya",c.expected_net_weight?.let{weightKG(it)}?:"Belum dapat dihitung")
   InfoRow("Netto timbang",c.actual_net_weight?.let{weightKG(it)}?:if(c.status=="missing_empty")"Berat kosong belum ada" else "Belum ditimbang")
   c.difference?.let{Text(weightDifference(it),style=MaterialTheme.typography.titleMedium,color=if(it==0.0)MaterialTheme.colorScheme.primary else MaterialTheme.colorScheme.error)}
   if(c.status=="missing_reference")Text("Acuan belum lengkap: ${c.missing_reference_count} muatan belum memiliki berat per satuan. Selisih belum dapat ditentukan.")
   if(c.status=="missing_empty")Text("Berat kosong belum ada: netto dan selisih tidak dapat dihitung.")
   if(c.status=="no_loads")Text("Belum ada muatan.")
  }
 }
}
