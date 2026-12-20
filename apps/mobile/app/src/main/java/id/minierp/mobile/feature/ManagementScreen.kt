package id.minierp.mobile.feature

import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.outlined.MoreVert
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import id.minierp.mobile.core.ui.*
import id.minierp.mobile.core.model.*

@Composable
fun IdentityManagementMenu(vm:OperationsViewModel,state:OperationsState,resource:String,id:String){
 if(!state.can("$resource.update")&&!state.can("$resource.delete"))return
 var menu by remember{mutableStateOf(false)};var deleting by remember{mutableStateOf(false)};var reason by rememberSaveable{mutableStateOf("")}
 Box {
  IconButton(onClick={menu=true},enabled=!state.busy){Icon(Icons.Outlined.MoreVert,"Aksi pengelolaan")}
  DropdownMenu(expanded=menu,onDismissRequest={menu=false}){
   if(state.can("$resource.update"))DropdownMenuItem(text={Text("Edit identitas")},onClick={menu=false;vm.editIdentity()})
   if(state.can("$resource.delete"))DropdownMenuItem(text={Text("Hapus ke Sampah")},onClick={menu=false;reason="";deleting=true})
  }
 }
 if(deleting)AlertDialog(onDismissRequest={if(!state.busy)deleting=false},title={Text("Pindahkan ke Sampah?")},text={Column(verticalArrangement=Arrangement.spacedBy(12.dp)){Text("Data dapat dipulihkan. Ini bukan pencatatan kendaraan keluar. Audit tetap disimpan.");Field("Alasan penghapusan",reason,enabled=!state.busy){reason=it};state.error?.let{Text(it,color=MaterialTheme.colorScheme.error)}}},confirmButton={TextButton(enabled=!state.busy&&reason.trim().length in 3..500,onClick={vm.deleteIdentity(resource,id,reason)}){Text("Hapus ke Sampah")}},dismissButton={TextButton(enabled=!state.busy,onClick={deleting=false}){Text("Batal")}})
}

@Composable
fun IdentityEditScreen(vm:OperationsViewModel,state:OperationsState,modifier:Modifier){
 val visit=state.selected;val car=state.selectedVehicle?.vehicle
 val resource=if(visit!=null)"visits" else "vehicles"
 val id=visit?.id?:car?.qr_code?:return
 var plate by rememberSaveable(id){mutableStateOf(formatPlate(visit?.vehicle?.plate?:car?.plate.orEmpty()))}
 var name by rememberSaveable(id){mutableStateOf(visit?.driver_name?:car?.driver_name.orEmpty())}
 var phone by rememberSaveable(id){mutableStateOf(visit?.phone?:car?.phone.orEmpty())}
 var expedition by rememberSaveable(id){mutableStateOf(visit?.expedition?.id?:car?.expedition_id)}
 var reason by rememberSaveable(id){mutableStateOf("")}
 var search by rememberSaveable(id){mutableStateOf("")}
 Column(modifier.verticalScroll(rememberScrollState()).padding(20.dp),verticalArrangement=Arrangement.spacedBy(16.dp)){
  Text("Edit identitas",style=MaterialTheme.typography.headlineMedium)
  Text(if(resource=="vehicles")"QR tetap sama; transaksi lama tidak berubah." else "Koreksi hanya pada transaksi ini. Status dan muatan mengikuti alur operasional.")
  Field("Nomor polisi",plate,enabled=!state.busy){plate=it}
  Field("Nama supir",name,enabled=!state.busy){name=it}
  Field("Nomor telepon",phone,enabled=!state.busy){phone=it}
  Field("Cari ekspedisi",search,enabled=!state.busy){search=it}
  Choice("Ekspedisi",state.expeditions.filter{it.id==expedition||it.name.contains(search,true)}.map{it.id to it.name},expedition,enabled=!state.busy){expedition=it}
  Field("Alasan perubahan",reason,enabled=!state.busy){reason=it}
  Button(enabled=!state.busy&&state.can("$resource.update")&&normalizePlate(plate).matches(Regex("^[A-Z0-9]{3,12}$"))&&name.trim().length in 2..100&&phone.trim().length in 8..32&&reason.trim().length in 3..500&&expedition!=null,onClick={expedition?.let{vm.saveIdentity(resource,id,mapOf("plate" to normalizePlate(plate),"driver_name" to name.trim(),"phone" to phone.trim(),"expedition_id" to it,"reason" to reason.trim()))}},modifier=Modifier.fillMaxWidth()){Text("Simpan perubahan")}
  OutlinedButton(onClick=vm::back,enabled=!state.busy,modifier=Modifier.fillMaxWidth()){Text("Kembali")}
 }
}

@Composable
fun ManagementTrashScreen(vm:OperationsViewModel,state:OperationsState,modifier:Modifier){
 val resources=listOf("vehicles","visits").filter{r->listOf("delete","restore","purge").any{state.can("$r.$it")}}
 if(!state.can("trash.read")||resources.isEmpty())return
 var resource by rememberSaveable{mutableStateOf(resources.first())};var query by rememberSaveable{mutableStateOf("")}
 var selected by remember{mutableStateOf(setOf<String>())};var pending by remember{mutableStateOf<String?>(null)};var all by remember{mutableStateOf(false)};var reason by rememberSaveable{mutableStateOf("")}
 LaunchedEffect(resource){selected=emptySet();vm.loadTrash(resource)}
 Column(modifier.verticalScroll(rememberScrollState()).padding(20.dp),verticalArrangement=Arrangement.spacedBy(12.dp)){
  Text("Sampah",style=MaterialTheme.typography.headlineMedium)
  Text("Hapus permanen operasional mencakup muatan, timbang, dan gerbang. Audit tetap tersimpan.")
  Row{resources.forEach{r->FilterChip(selected=resource==r,onClick={if(!state.busy){resource=r;query=""}},label={Text(if(r=="vehicles")"Kendaraan" else "Operasional")})}}
  Field("Cari di Sampah",query,enabled=!state.busy){query=it}
  OutlinedButton(enabled=!state.busy,onClick={selected=emptySet();vm.loadTrash(resource,query)}){Text("Cari / perbarui")}
  Row{Checkbox(checked=state.trash.isNotEmpty()&&state.trash.all{it.id in selected},enabled=!state.busy,onCheckedChange={selected=if(it)state.trash.map{it.id}.toSet() else emptySet()});Text("Pilih seluruh halaman",Modifier.padding(top=12.dp))}
  state.trash.forEach{row->Row{Checkbox(checked=row.id in selected,enabled=!state.busy,onCheckedChange={selected=if(it)selected+row.id else selected-row.id});Column{Text(if(resource=="vehicles")formatPlate(row.name.substringBefore(" · "))+" · "+row.name.substringAfter(" · ") else row.name);Text(row.deleted_at,style=MaterialTheme.typography.bodySmall)}}}
  if(state.trash.isEmpty())Text("Tidak ada data di Sampah.")
  if(state.can("$resource.restore")){
   OutlinedButton(enabled=!state.busy&&selected.isNotEmpty(),onClick={all=false;reason="";pending="restore"}){Text("Pulihkan terpilih")}
   OutlinedButton(enabled=!state.busy&&state.trashTotal>0,onClick={all=true;reason="";pending="restore"}){Text("Pulihkan semua")}
  }
  if(state.can("$resource.purge"))OutlinedButton(enabled=!state.busy&&selected.isNotEmpty(),onClick={all=false;reason="";pending="purge"}){Text("Hapus permanen terpilih")}
  Row(horizontalArrangement=Arrangement.spacedBy(8.dp)){
   TextButton(enabled=!state.busy&&state.trashPage>1,onClick={selected=emptySet();vm.loadTrash(resource,query,state.trashPage-1)}){Text("Sebelumnya")}
   Text("${state.trashPage} · ${state.trashTotal} data",Modifier.padding(top=12.dp))
   TextButton(enabled=!state.busy&&state.trashPage*50<state.trashTotal,onClick={selected=emptySet();vm.loadTrash(resource,query,state.trashPage+1)}){Text("Berikutnya")}
  }
 }
 if(pending!=null)AlertDialog(onDismissRequest={if(!state.busy)pending=null},title={Text(if(pending=="purge")"Hapus permanen?" else "Pulihkan data?")},text={Column{Text(if(all)"Seluruh data jenis ini di Sampah, termasuk di luar pencarian, akan dipulihkan." else "${selected.size} data dipilih. Hapus permanen tidak dapat dipulihkan.");Field("Alasan tindakan",reason,enabled=!state.busy){reason=it};state.error?.let{Text(it,color=MaterialTheme.colorScheme.error)}}},confirmButton={TextButton(enabled=!state.busy&&reason.trim().length in 3..500,onClick={pending?.let{vm.manageTrash(resource,it,selected.toList(),all,reason){pending=null;selected=emptySet();query=""}}}){Text("Konfirmasi")}},dismissButton={TextButton(enabled=!state.busy,onClick={pending=null}){Text("Batal")}})
}
