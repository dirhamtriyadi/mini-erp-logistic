# Design: alur gerbang → timbang kosong → muat → checker → timbang isi → keluar

Tanggal: 2026-12-24. Pengguna menyetujui semua rekomendasi dan meminta langsung dikerjakan.

## Maksud

Mengikuti urutan operasi lapangan yang sebenarnya:

1. Satpam scan saat masuk/parkir.
2. Timbang kosong (timbang 1). **Opsional.** Lalu antri muat.
3. Gudang scan, memuat, mengisi barang + qty, dan memilih **tipe mobil** dari daftar master.
4. Checker mengecek dan klik **Muat selesai**.
5. Timbang isi. Kendaraan parkir lagi (sopir mengurus surat jalan).
6. Satpam scan keluar.

## Pendekatan yang dipertimbangkan (timbang 1 dilewati)

- **A (dipilih):** berat kosong boleh diisi belakangan, saat timbang isi. Data paling lengkap, tetap fleksibel.
- B: berat bersih dibiarkan kosong. Paling sederhana, tapi laporan bisa bolong.
- C: berat kosong standar per tipe mobil. Otomatis tapi hanya perkiraan; butuh data tare per tipe.

## Keputusan (semua adalah keputusan builder, disetujui sebagai "ikut rekomendasi")

### Status

- Tidak ada status baru. Gate entry tetap → `queued`. Timbang kosong adalah aksi opsional selama `queued` atau `loading`, tanpa mengubah status.
- `loading` → `loaded` (`POST /complete`) sekarang dilakukan **checker**. Syarat: minimal 1 muatan **dan** tipe mobil sudah dipilih.
- `loaded` → `waiting_exit` lewat timbang isi. Label `waiting_exit` menjadi "Parkir · urus surat jalan".
- Exit mensyaratkan `loaded_weight` terisi (bukan sekadar baris weighing ada).

### Timbangan

- Migrasi `016`: `weighings.empty_weight`, `loaded_weight`, `net_weight` menjadi nullable. Tambah `empty_weighed_by`, `empty_weighed_at`, `loaded_weighed_by`, `loaded_weighed_at`. Isi kolom baru dari `user_id`/`created_at` untuk data lama. CHECK lama tetap (lolos pada NULL). `UNIQUE(visit_id)` tetap.
- `POST /visits/:id/weigh-empty` `{empty_weight}` — izin `weighings.create`; status `queued` atau `loading`; 409 jika berat kosong sudah tercatat. Audit `weigh_empty`.
- `POST /visits/:id/weigh` `{loaded_weight, empty_weight?}` — status `loaded`. `empty_weight` opsional:
  - jika berat kosong belum tercatat dan dikirim → dipakai;
  - jika sudah tercatat dan dikirim nilai yang sama → diterima; beda → 409;
  - net = loaded − empty hanya jika empty ada; jika ada, wajib loaded > empty.
  - Klien lama yang mengirim keduanya tetap berfungsi (kompatibel mundur).
  - Audit `weigh_loaded`.
- `CompareWeight`: actual hanya jika `net_weight` tidak null; jika tidak ada net setelah timbang isi → status `missing_empty` (baru) / tetap `not_weighed` sebelum timbang isi.
- Dashboard dan export menangani NULL; export menambah kolom di akhir (waktu & petugas timbang kosong/isi).

### Tipe mobil

- Tabel master `vehicle_types` (id, name unik, active, timestamps, soft delete jika item memakainya) mengikuti pola master barang di modul catalog, CRUD di halaman master data web.
- Izin baru `vehicle_types.read` (gudang, checker, timbang, satpam, admin) dan `vehicle_types.manage` (admin).
- Kunjungan menyimpan `vehicle_type_id` + snapshot `vehicle_type_name_at_load`. Diset gudang lewat `PUT /visits/:id/vehicle-type` `{vehicle_type_id}`, izin `loads.add`, hanya saat `loading`. Tipe tidak aktif ditolak.

### Checker

- Role baru `checker`: `visits.read`, `loads.complete`, `vehicle_types.read`, `items.read` (atau izin baca katalog yang setara).
- Migrasi mencabut `loads.complete` dari role `gudang` (bawaan). Admin tetap punya semua.

### Klien

- Web dan Android: tombol timbang kosong (opsional) saat antri/muat; pilih tipe mobil saat muat; tombol "Muat selesai" hanya untuk pemegang `loads.complete`; form timbang isi menampilkan berat kosong yang sudah ada atau input opsional; tangani nilai timbang null; label status baru.

## Non-goal

- Tidak ada pelacakan surat jalan (hanya label status).
- Tidak ada tare otomatis per tipe mobil.
- Tidak menaikkan versi rilis dalam perubahan ini; diputuskan saat rilis (lihat docs/versioning.md).

## Kompatibilitas

Perubahan bersifat menambah (MINOR): endpoint lama tetap menerima format lama. Klien lama yang tidak memilih tipe mobil tidak bisa menyelesaikan muat — itu memang aturan bisnis baru; perlu APK baru.
