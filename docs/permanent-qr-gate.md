# Kendaraan tetap, gate-in, dan batal muat

Satu nomor polisi memiliki satu identitas kendaraan dan QR tetap. Nomor polisi standar ditampilkan dengan strip, misalnya `AA-1234-BCD`, pada web, Android, dan Excel. Input/pencarian menerima spasi, strip, atau tanpa pemisah; ketiganya tetap satu identitas dan QR yang sama. Nama supir, nomor kontak, dan ekspedisi adalah profil terkini; setiap kunjungan menyimpan snapshot sendiri. Supir berganti tidak membuat QR baru dan tidak menimpa identitas pada kunjungan lama.

## Alur web dan Android

1. Daftarkan kendaraan sekali melalui Driver atau petugas dengan `vehicles.manage`. Output hanya QR `{"vehicle_id":"UUID-kendaraan"}`. Simpan SVG dari web atau QR pada perangkat.
2. Satpam memilih **Kendaraan & QR**, memindai QR atau mencari nomor polisi. Jika belum terdaftar, petugas dapat mendaftarkannya terlebih dahulu.
3. Tanpa kunjungan aktif, cocokkan nama supir, nomor kontak, ekspedisi, lalu **Konfirmasi masuk & buat antrian**. Backend membuat kunjungan, nomor antrian, waktu masuk, dan nama satpam dalam satu transaksi.
4. Jika ada kunjungan aktif, QR membuka kunjungan itu. Scan/read tidak menulis data dan tidak membuat transaksi baru otomatis. Gudang menjalankan muat, revisi, selesai muat; timbang mencatat kosong/isi dan netto.
5. Saat keluar, satpam memindai QR yang sama, membuka kunjungan aktif dan mengonfirmasi **Kendaraan keluar**. Backend memeriksa seluruh persyaratan lagi.
6. Pada kedatangan selanjutnya, scan QR yang sama lalu konfirmasi masuk baru. Identitas kendaraan dan QR tetap; ID kunjungan dan nomor antrian baru.

Pendaftaran nopol duplikat ditolak. Tidak perlu mendaftarkan ulang kendaraan yang kembali. Jika QR hilang, petugas mencari nopol dan menampilkan/mengunduh QR. Nomor HP hanya kontak, bukan bukti kepemilikan atau cara memulihkan riwayat sesi supir.

## Tidak jadi muat

Pembatalan tidak menghapus transaksi dan tidak berarti kendaraan sudah keluar:

1. Satpam mengisi alasan, memastikan kendaraan kosong, dan memilih **Batalkan muat**. Bila ada muatan tercatat, seluruhnya harus dibongkar/dikembalikan. Konfirmasi pada dialog adalah keputusan satpam sendiri, bukan permintaan ACC.
2. Satu transaksi langsung mencatat keputusan final, petugas, waktu, dan seluruh pengembalian (`load_returns`). Status menjadi `cancelled_waiting_exit`, tanpa tahap persetujuan. Qty muatan asli dipertahankan untuk audit; muat normal dibekukan.
3. Timbangan mencatat berat kosong aktual bila diwajibkan kebijakan. Penimbangan tidak menyetujui atau menolak pembatalan yang sudah berlaku.
4. Saat kendaraan benar-benar meninggalkan gerbang, satpam mencatat **Kendaraan keluar**. Status akhir `exited`, hasil `cancelled`. Pembatalan dan waktu keluar merupakan dua kejadian berbeda.

Default `CANCEL_REQUIRE_WEIGHING=true`: kendaraan batal wajib ditimbang kosong. Jika bisnis mengizinkan pengecualian, set `false` pada `.env` server dan recreate API melalui deploy. Pengecualian tidak otomatis: satpam juga harus memiliki `visits.cancel.waive_weighing`, mencentang pengecualian dan menjelaskan alasan pengecualian pada alasan pembatalan. Jika kebijakan diubah kembali menjadi wajib sebelum keluar, pengecualian lama tidak dapat melewati pemeriksaan server.

Tidak tersedia pembukaan kembali pembatalan atau pengurangan sebagian muatan untuk keluar. Untuk batal, seluruh muatan harus kembali dan kendaraan harus kosong. Koreksi jumlah sebelum muat final tetap melalui revisi beralasan.

## Permissions

| Permission                     | Fungsi                                               | Role awal                      |
| ------------------------------ | ---------------------------------------------------- | ------------------------------ |
| `visits.create`                | Pendaftaran kendaraan oleh sesi supir                | driver (dibatasi sesi)         |
| `vehicles.read`                | Baca/cari kendaraan dan QR                           | admin, gudang, timbang, satpam |
| `vehicles.manage`              | Daftar identitas kendaraan oleh petugas              | admin, satpam                  |
| `gate_in.create`               | Konfirmasi masuk, snapshot identitas, buat kunjungan | admin, satpam                  |
| `visits.cancel.request`        | Batalkan langsung dengan alasan                      | satpam                         |
| `visits.cancel.waive_weighing` | Pengecualian jika kebijakan server mengizinkan       | satpam                         |
| `weighings.create`             | Timbang normal atau kosong pembatalan                | admin, timbang                 |
| `gate_out.create`              | Konfirmasi keluar normal/batal                       | admin, satpam                  |

Role tetap dinamis; izin dapat diberikan langsung ke user. Role khusus perlu diberi izin baru melalui halaman akses, termasuk `expeditions.read` untuk formulir identitas dan `visits.read` untuk operasional. Migration 011 memindahkan seluruh izin keputusan pembatalan bawaan ke satpam dan mencabutnya dari role admin/gudang/timbang; seeder tidak perlu dijalankan ulang dan password tidak diubah. Sesi supir tidak dapat memperoleh hak petugas meskipun role defaultnya salah diberi permission petugas.

## API dan konsistensi

- `POST /api/v1/vehicles`: identitas baru, 201 + Location. `GET /vehicles` mendukung q/page/per_page/sort_by/order; driver dibatasi sesi.
- `GET /api/v1/vehicles/{qr}`: kendaraan, kunjungan aktif, `last_visit_id`.
- `POST /api/v1/vehicles/{qr}/entry`: nama, kontak, expedition_id, `previous_visit_id` dari lookup terbaru. 201 baru, 200 jika masih ada kunjungan aktif. Lock kendaraan dan unique index membatasi satu kunjungan aktif. Retry lama setelah kunjungan sudah keluar ditolak 409 sampai petugas memindai/memperbarui lagi.
- `POST /api/v1/visits/{id}/cancellation`: keputusan final satpam, body `reason`, `empty_confirmed: true`, `returns: [{load_id, qty}]`, dan opsional `waive_weighing`. Returns harus memuat seluruh qty muatan.
- `POST /api/v1/visits/{id}/cancellation/weigh`: catat berat kosong setelah pembatalan. Endpoint lama `/cancellation/confirm-empty` dan `/cancellation/approve` mengembalikan 410; tidak lagi menjalankan keputusan.
- `POST /api/v1/visits/{id}/exit`: keluar normal atau batal dengan validasi server.
- `POST /api/v1/visits` lama dinonaktifkan (410 untuk pemanggil yang memiliki izin). Kunjungan tidak dapat dibuat melewati gate-in.

Seluruh endpoint terdokumentasi di Gin Swagger. Mutasi mengunci kunjungan dan mencatat audit. Laporan Excel mempertahankan empat sheet serta menambahkan hasil kunjungan, gate-in, alasan/petugas/waktu pembatalan, timbang batal, qty kembali dan qty keluar. Dashboard menampilkan status pembatalan; tonase tidak menghitung kunjungan yang sedang/sudah dibatalkan. Berat normal lama tetap disimpan untuk audit.

## Upgrade

Migration `010_vehicle_identity_and_cancellation.sql` memberikan QR tetap ke kendaraan lama, mengambil profil terkini dari kunjungan terakhir, dan mengisi snapshot riwayat dari data yang masih tersedia. Nama historis yang sudah berubah sebelum migration tidak dapat direkonstruksi. Kunjungan lama tetap dapat diselesaikan; tidak dibuat waktu masuk/nama satpam fiktif untuk histori lama.

QR lama `{"id":"UUID-kunjungan"}` tetap membuka kunjungan lama. Untuk kedatangan berikutnya ambil QR kendaraan tetap dari **Kendaraan & QR**. Deploy migration/backend/frontend bersama lalu distribusikan APK 0.2.2 (versionCode 4) yang ditandatangani dengan keystore yang sama. APK lama tidak dapat mendaftarkan transaksi langsung lagi. Jangan rollback ke API lama yang belum memahami status pembatalan; gunakan perbaikan maju dan backup deployment.

Tidak perlu menghapus volume, mereset akun atau mengubah secret. Default kebijakan timbang otomatis true bila variabel belum ada. Pengujian lint/build tidak menggantikan pemeriksaan fisik kendaraan dan UAT perangkat; emulator tidak dijalankan.

## Penanggung jawab pembatalan

Pembatalan ditangani satpam karena satpam yang memeriksa kendaraan saat hendak keluar kosong. Menu pembatalan tidak tampil untuk admin/gudang secara bawaan dan endpoint menolak tindakan mereka. Penimbangan tetap tugas petugas timbang sesuai kebijakan yang berlaku. Izin langsung dan role khusus yang pernah diberikan secara eksplisit tetap dipertahankan; atur hanya untuk petugas yang menjalankan fungsi satpam. Backend tidak mengandalkan nama role, sehingga role satpam boleh diganti namanya.

Migration 012 mengisi metadata pembatalan dari keputusan lama yang sudah disetujui, tanpa mengubah waktu atau petugas historis. Pengajuan lama yang belum final diselesaikan satpam melalui formulir pembatalan langsung; pengembalian yang sudah tercatat tidak digandakan. Permission persetujuan/pemeriksaan terpisah lama tidak digunakan endpoint mana pun dan dicabut dari role bawaan.
