# Audit aktivitas Mini ERP

Audit sistem tersedia lewat menu **Audit aktivitas**, `GET /api/v1/admin/activity-logs`, dan detail `GET /api/v1/admin/activity-logs/{log}`. Semua membutuhkan permission **`audit.read`**; tidak ada pengecualian berdasarkan nama role. Endpoint hanya membaca histori.

## Yang direkam

| Jenis               | Cakupan                                                                                                                 |
| ------------------- | ----------------------------------------------------------------------------------------------------------------------- |
| `request_started`   | Mutasi (metode selain GET/HEAD/OPTIONS) serta ekspor Excel, sebelum autentikasi/handler dijalankan                      |
| `request_completed` | Hasil mutasi/ekspor; juga GET/HEAD/OPTIONS yang gagal (HTTP >=400), termasuk akses ditolak, rate-limit dan server error |
| `data_change`       | INSERT/UPDATE/DELETE pada tabel bisnis, dengan snapshot sebelum dan sesudah dalam transaksi yang sama                   |

Log mencakup timestamp database, request ID, ID/nama pelaku terverifikasi, DB user, aksi, route/method, ID resource, status HTTP, durasi, IP peer, dan user agent. Login/OTP yang gagal menyimpan `attempted_subject` (username/HP yang dicoba) sebagai input pengguna, **bukan pelaku yang dianggap sudah terautentikasi**. Login berhasil dan logout dengan sesi valid memiliki atribusi user.

Perubahan dicatat untuk user/soft-delete/password marker, role, permission, ketiga tabel grant RBAC, default OTP, barang, ekspedisi, kendaraan, kunjungan, muatan, revisi, timbang, gate-out, audit kunjungan, challenge OTP historis, dan sesi kontak supir. Sesi kontak memakai actor `driver-session:<UUID>` tanpa ID user; nomor HP bukan identitas terverifikasi. Seeder diberi nama pelaku `system:seed`. Mutasi SQL langsung tanpa konteks request diberi pelaku `database:<db_user>` dan request ID kosong.

Password, hash password, OTP/kode OTP, hash OTP, token, cookie, Authorization, dan body request/response mentah **tidak disimpan**. Perubahan kredensial ditandai `credential_changed` tanpa menyalin nilainya. SQL logger produksi tidak mencetak parameter SQL dan recovery tidak mendump header request. Log tetap mengandung data operasional/identitas yang diperlukan untuk investigasi; akses dibatasi permission audit.

Cakupan adalah aktivitas yang mencapai backend dan perubahan pada tabel yang dipasangi trigger. Klik UI yang tidak mengirim request, aksi Android saat offline, akses yang ditolak sebelum mencapai aplikasi, dan DDL administrator bukan aktivitas yang dapat diamati middleware ini. `/healthz` dan aset/dokumen `/swagger/*` dikecualikan untuk menghindari log pemeriksaan infrastruktur. IP adalah alamat peer yang diamati backend; di balik proxy bisa berupa IP proxy karena aplikasi tidak mempercayai forwarded header sembarangan.

## Konsistensi dan perlindungan histori

Migrasi `005_activity_log.sql` membuat tabel `activity_logs` beserta trigger. Trigger perubahan berjalan dalam transaksi bisnis: rollback membatalkan perubahan sekaligus log perubahan tersebut. Jika insert log perubahan gagal, mutasi juga gagal. Request gagal tetap memiliki event request tersendiri di luar transaksi bisnis.

Request memakai koneksi PostgreSQL yang dipinjam khusus sampai handler selesai. Identitas diverifikasi lalu diteruskan ke trigger melalui session setting; setting dikosongkan sebelum koneksi kembali ke pool. Uji paralel memeriksa bahwa identitas tidak tertukar dan tidak tertinggal pada pekerjaan database berikutnya.

Untuk mutasi dan ekspor, pencatatan `request_started` harus berhasil sebelum handler diproses; kegagalan menghasilkan **503**. Bila server mati setelah start atau penyimpanan completion gagal, event start tetap ada. Event tanpa completion perlu ditelusuri dengan request ID dan log server; itu tidak otomatis berarti aksi bisnis gagal. Perubahan yang sudah commit tetap memiliki `data_change`. Jika PostgreSQL sepenuhnya tidak tersedia, kegagalan penyimpanan ditulis ke stderr dengan request ID karena tidak mungkin menyimpan kejadian itu ke database yang sedang mati.

Trigger menolak UPDATE/DELETE/TRUNCATE pada histori audit dan revisi. TRUNCATE tabel bisnis juga ditolak agar tidak melewati row-level audit. Tidak ada endpoint untuk mengubah atau menghapus log.

Perlindungan ini bukan bukti kebal administrator: pemilik schema/superuser dapat mengubah trigger atau DDL. Produksi perlu memisahkan hak runtime dan migrasi, membatasi akses database, serta menyimpan backup/salinan log di lokasi terpisah. Tidak ada klaim deteksi otomatis atau jaminan bahwa semua kecurangan pasti terdeteksi.

## Pencarian

Parameter umum: `page`, `per_page` (maksimal 100), `sort_by`, `order`, `q`. Kolom sorting: `id`, `created_at`, `actor_id`, `status`, `resource`.

Filter tambahan: `scope` (`important` default atau `all`), `kind`, `actor_id`, `request_id`, `resource`, `resource_id`, `status`, `from`, `to`. Tanggal memakai `YYYY-MM-DD`, WIB, batas `to` inklusif.

```http
GET /api/v1/admin/activity-logs?kind=data_change&resource=loads&actor_id=12&from=2026-12-01&to=2026-12-19&sort_by=created_at&order=desc
```

Untuk investigasi, cari perubahan resource, buka sebelum/sesudah, lalu gunakan request ID untuk melihat start/result dan perubahan lain dalam request yang sama. Pembacaan audit yang berhasil hanya masuk log akses teknis; kegagalannya tetap masuk audit. Halaman menggunakan refresh manual. Cakupan `important` menyembunyikan polling GET lama dari daftar, tanpa menghapusnya. Pilih **Seluruh riwayat tersimpan** (`scope=all`) untuk melihat semua event lama atau korelasi request secara lengkap. Detail berdasarkan ID tetap dapat diakses dengan permission yang sama.

## Penyimpanan dan upgrade

Jalankan `make migrate` sebelum backend baru digunakan. Data lama tidak dihapus dan log historis kunjungan/revisi tetap tersedia. Snapshot audit global hanya tersedia untuk perubahan **setelah** migrasi diterapkan; data lama tidak dibuatkan histori palsu.

Audit database tetap append-only tanpa penghapusan otomatis. Riwayat lama tidak dihapus atau dipindahkan. Perubahan kebijakan pencatatan tidak membutuhkan migrasi baru. Arsip audit permanen memerlukan prosedur DBA dan backup terverifikasi.

### Log akses teknis

Setiap request (kecuali health check dan Swagger) menghasilkan satu baris JSON `msg=http_access` ke stdout API. GET/HEAD/OPTIONS berhasil hanya masuk log ini, kecuali `/api/v1/admin/report.xlsx` yang tetap diaudit. Log berisi request ID, template route, method, status, durasi, actor ID terverifikasi (0 jika anonim), dan IP; tidak mencatat query string, path mentah yang tidak dikenal, body, token, cookie, atau header kredensial. Error GET tetap memiliki satu `request_completed` di database; tidak ada `request_started` untuk GET rutin.

Compose development dan production memakai Docker logging driver `local` untuk API, maksimum **3 file × 10 MB** sebelum kompresi/overhead. Log tertua dirotasi otomatis; retensi ini **berdasarkan ukuran, bukan jumlah hari**. Log teknis tidak menjadi arsip audit permanen dan dapat hilang saat container diganti. Gunakan pengumpul log eksternal jika dibutuhkan retensi berdasarkan hari atau lintas deployment.

```bash
docker compose --env-file .env -f compose.production.yaml logs --since 1h api
```

Rotasi berlaku setelah container API dibuat ulang oleh deployment. Tidak ada perubahan `.env` yang diperlukan. Pantau pertumbuhan audit database dan kapasitas disk secara terpisah.

### Polling frontend

Dashboard mengambil ringkasan dan antrian setiap 10 detik; halaman antrian hanya mengambil antrian. Halaman master/access/audit tidak lagi mengambil dashboard dan antrian di latar belakang. Sesi/permissions diperiksa paling sering tiap 60 detik saat polling (dan langsung setelah perubahan akses oleh pengguna); otorisasi setiap request tetap diperiksa backend. Detail kunjungan dan WhatsApp hanya polling saat halamannya dibuka. Semua timer polling berhenti saat tab tersembunyi, dilanjutkan segera ketika tab aktif, dan menunggu request sebelumnya selesai sebelum menjadwalkan request berikutnya.

Nama internal session setting audit `aruslog.*` dipertahankan sebagai kontrak kompatibilitas migrasi 005 yang sudah terpasang. Nama ini bukan branding aplikasi dan tidak mengubah pencatatan pelaku saat project berganti nama menjadi Mini ERP.
