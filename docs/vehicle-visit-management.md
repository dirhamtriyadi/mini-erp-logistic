# Edit kendaraan dan pengelolaan transaksi

Web dan Android menyediakan edit identitas, soft delete, restore, dan hapus permanen. Role admin memperoleh permission baru melalui migration 014 dan seeder. Role lain atau user dengan permission langsung dapat diberi akses terpisah:

| Data        | Edit              | Soft delete       | Restore            | Hapus permanen   |
| ----------- | ----------------- | ----------------- | ------------------ | ---------------- |
| Kendaraan   | `vehicles.update` | `vehicles.delete` | `vehicles.restore` | `vehicles.purge` |
| Operasional | `visits.update`   | `visits.delete`   | `visits.restore`   | `visits.purge`   |

Untuk halaman daftar/detail/edit, berikan juga permission baca terkait (`vehicles.read` atau `visits.read`), serta `expeditions.read` untuk pilihan ekspedisi. Sampah memerlukan `trash.read` dan permission tindakan pada resource yang dipilih. Permission master-data lama (`trash.restore`/`trash.purge` plus permission pengelolaan master) tetap berlaku pada user, role, barang, dan ekspedisi.

## Edit

- Pilih menu titik tiga → **Edit**. Web membuka halaman edit khusus; Android membuka layar edit. Nopol, nama supir, nomor telepon, dan ekspedisi dapat dikoreksi. Alasan wajib, 3–500 karakter.
- Edit kendaraan mempertahankan ID dan QR; snapshot transaksi lama tidak ditimpa. Nomor polisi tetap unik, termasuk kendaraan yang ada di Sampah. Pulihkan kendaraan lama untuk menggunakan identitas yang sama.
- Edit operasional hanya mengoreksi snapshot identitas transaksi tersebut. Tidak mengubah kendaraan induk, status bisnis, antrian, muatan, berat, atau waktu gerbang. Muatan mengikuti revisi beralasan dan status mengikuti proses operasional. Ini bukan endpoint untuk memundurkan status atau menciptakan gate-out.
- Perubahan nama/kontak melepaskan tautan sesi supir pada data yang diedit; nomor telepon tidak diperlakukan sebagai bukti kepemilikan sesi.
- Pilihan ekspedisi memuat seluruh halaman API dan dapat dicari. Data terhapus tidak tersedia untuk pilihan baru.

## Soft delete dan Sampah

**Hapus ke Sampah** meminta alasan dan konfirmasi. Kendaraan dengan kunjungan aktif ditolak: selesaikan kunjungan atau hapus transaksi yang salah terlebih dahulu. Menghapus transaksi aktif bukan konfirmasi bahwa kendaraan sudah keluar secara fisik.

Transaksi di Sampah hilang dari antrian, pencarian normal, dashboard, laporan Excel, dan endpoint operasional; data muatan/timbang/gerbang tetap utuh untuk restore. QR kendaraan terhapus tidak dapat digunakan gate-in.

Menu **Sampah → Kendaraan / Operasional** mendukung pencarian, pagination, pemilihan satu/terpilih, **Pulihkan semua**, dan **Hapus permanen terpilih**. Di web tersedia sorting; di Android urutan waktu hapus terbaru. Restore-all mencakup seluruh resource, bukan hanya hasil pencarian. Setiap batch atomik: jika salah satu item gagal, semuanya dibatalkan.

Restore operasional memerlukan kendaraan induk yang sudah dipulihkan. Restore transaksi aktif ditolak jika kendaraan sudah mempunyai transaksi aktif lain. Tidak ada perubahan status otomatis atau QR baru saat restore. Hapus permanen hanya dapat dilakukan pada data yang sudah di Sampah dan memerlukan alasan.

## Hapus permanen dan audit

Hapus permanen operasional menghapus transaksi beserta muatan, catatan timbang, gate-in/out, dan pembatalannya. Audit aktivitas, riwayat status, revisi qty, dan bukti pengembalian muatan tetap immutable dengan ID asal sebagai referensi historis. Trigger audit menyimpan sebelum/sesudah perubahan, pelaku, dan alasan (`change_reason`), termasuk gambar data sebelum dihapus. Referensi histori tetap tersedia meskipun record operasionalnya sudah tidak ada.

Kendaraan baru dapat dihapus permanen jika tidak memiliki referensi transaksi, termasuk transaksi di Sampah. Hapus permanen transaksi terkait terlebih dahulu. Tidak ada purge-all tanpa pemilihan ID.

## API dan upgrade

- `PATCH /api/v1/vehicles/{qr}` dan `PATCH /api/v1/visits/{id}`: `plate`, `driver_name`, `phone`, `expedition_id`, `reason`.
- `DELETE` pada URL yang sama: JSON `{"reason":"Alasan penghapusan"}`; soft delete.
- `GET /api/v1/admin/trash/{vehicles|visits}`: pagination/sorting/pencarian.
- `POST /api/v1/admin/trash/{resource}/restore`: `{"ids":["ID"],"reason":"..."}` atau `{"all":true,"reason":"..."}`.
- `POST /api/v1/admin/trash/{resource}/purge`: `{"ids":["ID"],"reason":"..."}`. Maksimal 100 ID unik. ID kendaraan pada Sampah adalah ID numerik dalam string, bukan UUID QR; ID operasional adalah UUID dalam string.

Deploy migration/backend/frontend bersama; tidak perlu reset data atau rerun seeder. Migration 014 mempertahankan histori immutable, memvalidasi parent untuk penambahan histori baru, dan mengubah unique index kunjungan aktif agar mengecualikan transaksi di Sampah. Tidak boleh rollback ke binary lama yang belum mengenal soft delete.

Android 0.3.0 (versionCode 6) menyediakan layar edit dan Sampah untuk kendaraan/operasional. Sign APK release dengan keystore yang sama sebelum upgrade. Emulator tidak digunakan untuk verifikasi.
