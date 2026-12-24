# Mini ERP — alur bisnis operasional

## Cakupan implementasi

Stack: Go/Gin + GORM + PostgreSQL, Next.js + shadcn/ui + Zod + React Hook Form, Android Kotlin + Jetpack Compose Material 3. Web menjalankan seluruh alur dari login driver/registrasi sampai gate out; Android menjadi pendamping lapangan dan menggunakan API serta data yang sama. Satu aplikasi Android menampilkan menu berdasarkan permission efektif; empat fungsi lapangan tidak membutuhkan empat APK. PWA/Flask/Bootstrap diganti sesuai keputusan proyek.

| Kebutuhan            | Implementasi                                                                                                                                                                                                                |
| -------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Driver login HP      | Nomor HP kontak tanpa OTP; menerima 08… / 62… / +62…; sesi terpisah hanya melihat kunjungan yang dibuatnya.                                                                                                                 |
| Registrasi           | Nopol, nama supir, kontak, ekspedisi; menghasilkan QR kendaraan tetap. Antrian dan kunjungan baru dibuat oleh konfirmasi masuk satpam.                                                                                      |
| QR                   | Web/Android menampilkan QR `{"vehicle_id":"UUID-kendaraan"}` tanpa data pribadi. Petugas scan lalu mengambil detail dari API dengan autentikasi dan RBAC. Pencarian nopol/input ID sebagai alternatif.                      |
| Gudang               | Antrian → Mulai muat → pilih barang → qty → Simpan (beberapa barang) → pilih tipe mobil dari daftar master.                                                                                                                 |
| Revisi qty           | Pilih muatan → qty baru + alasan → Simpan revisi; jumlah lama/baru, ID pengguna, waktu, dan alasan disimpan atomik. Setelah selesai muat, revisi ditolak.                                                                   |
| Selesai muat         | Checker memeriksa lalu **Muat selesai**; ditolak jika tidak ada muatan atau tipe mobil belum dipilih.                                                                                                                       |
| Timbangan            | Timbang kosong (opsional) saat antri/muat; timbang isi setelah muat selesai. Berat kosong yang dilewati boleh diisi saat timbang isi. Netto hanya dihitung jika berat kosong ada, dan berat isi harus lebih besar.          |
| Satpam               | Scan/pilih kendaraan; kartu IZIN KELUAR berwarna hijau/teal hanya untuk kunjungan lengkap. Konfirmasi kendaraan keluar menyimpan waktu dan snapshot nama satpam. Backend memeriksa ulang, bukan mempercayai warna layar.    |
| Dashboard            | Kendaraan hari ini, sedang muat, menunggu timbang, keluar hari ini; grafik kedatangan 7 hari, refresh 10 detik tanpa reload. Tanggal operasional Asia/Jakarta.                                                              |
| Pencarian/pagination | Web: nomor polisi, filter status, sort/order, ukuran halaman 10/25/50/100. Android: debounce nopol, filter status, sort, halaman 50 kendaraan.                                                                              |
| Cache master         | Android menyimpan master barang dalam memori 5 menit, mengambil seluruh halaman, dan menyediakan refresh manual. Memilih barang tidak mengirim request baru. Ini padanan kebutuhan cache browser setelah beralih ke native. |
| Laporan Excel        | Empat sheet: Kunjungan, Muatan, Revisi, Riwayat. Rentang inklusif maksimal 31 hari berdasarkan registrasi WIB, maksimal 10.000 kunjungan. Snapshot database konsisten antar-sheet.                                          |
| Master data          | CRUD Barang, Ekspedisi, dan Tipe mobil; penghapusan masuk Sampah dan dapat dipulihkan; purge data yang direferensikan ditolak. Barang dan tipe mobil juga dapat dinonaktifkan.                                              |
| Pengguna dan akses   | Users dan Roles terpisah, multi-role + permission langsung, tanpa bypass nama admin. Katalog permission hanya baca.                                                                                                         |
| Audit                | Request backend dan perubahan data, actor, waktu, nilai sebelum/sesudah; revisi qty dan tahapan kunjungan; logout Android menghubungi backend. Timeline dan tabel revisi tersedia pada detail monitoring.                   |
| Docker dan CI/CD     | Dockerfile development/runtime, Compose PostgreSQL/migrate/seed/API/web, GitHub Actions build/check/smoke/publish dan deploy SSH yang dapat diaktifkan.                                                                     |

## Siapkan penggunaan pertama

1. Jalankan stack development dengan `docker compose -f compose.yaml -f compose.override.yaml up -d --build`. Tidak perlu `down -v`; perintah itu menghapus data.
2. Buka web `http://localhost:3001`, login akun seeder `admin` / `SetupAdmin123!`, lalu ganti password.
3. Tambahkan ekspedisi dan barang nyata beserta satuan melalui menu masing-masing. Jangan mengubah satuan barang untuk merepresentasikan produk berbeda; buat kode barang baru. Muatan menyimpan snapshot satuan saat transaksi.
4. Isi daftar tipe mobil (master data), lalu buat akun gudang, checker, timbang, satpam di Users; berikan role awal yang sesuai atau permission langsung. Berikan password awal kepada pemilik akun melalui saluran yang sesuai; masing-masing dapat menggantinya di Android → Akun.
5. Build/install APK debug menggunakan origin API yang dapat dijangkau HP, misalnya `-PapiBaseUrl=http://192.168.1.34:8081`. Base URL tanpa `/api/v1`. [Panduan LAN](development-lan.md).
6. Driver memilih Driver, mengisi nomor HP kontak, lalu langsung melanjutkan ke registrasi tanpa OTP.
7. Driver atau petugas membuka Daftar → mengisi kendaraan → mendaftar → menyimpan/menunjukkan QR tetap. Satpam scan QR → cocokkan identitas → Konfirmasi masuk & buat antrian. Daftar kunjungan supir hanya milik sesi yang sedang digunakan. Simpan QR sebelum keluar; nomor HP tidak memulihkan kunjungan dari sesi lain.
8. Gudang login Petugas → Antrian → cari/pilih kendaraan → Mulai muat → tambah barang/qty → revisi bila perlu → pilih tipe mobil. Checker memeriksa → Muat selesai.
9. Timbang: saat antri/muat boleh mencatat berat kosong (opsional); setelah muat selesai isi berat isi (dan berat kosong jika belum) → kendaraan parkir sementara sopir mengurus surat jalan.
10. Satpam scan QR atau cari nopol → pastikan IZIN KELUAR → Catat kendaraan keluar → konfirmasi. Kunjungan sudah keluar tidak dapat diproses keluar lagi.
11. Admin melihat monitoring, detail, riwayat/revisi, audit global, dan mengunduh Excel.

## Tahapan dan aturan transaksi

| Urutan | Kode         | Perilaku                                                                                               |
| ------ | ------------ | ------------------------------------------------------------------------------------------------------ |
| 1      | registered   | Status historis sebelum alur gate-in. Pendaftaran baru hanya membuat identitas kendaraan.              |
| 2      | queued       | Dibuat saat satpam mengonfirmasi masuk; antri muat. Timbang kosong opsional.                           |
| 3      | loading      | Gudang menambah muatan, merevisi qty, memilih tipe mobil. Timbang kosong masih boleh.                  |
| 4      | loaded       | Checker sudah menyatakan muat selesai; menunggu timbang isi.                                           |
| 5      | weighed      | Penimbangan tersimpan; langsung dilanjutkan ke waiting_exit dalam transaksi yang sama.                 |
| 6      | waiting_exit | Parkir · urus surat jalan; menunggu konfirmasi satpam. Surat jalan tidak dilacak sistem.               |
| 7      | exited       | Keluar; waktu dan satpam tercatat. QR yang sama dapat digunakan untuk masuk pada kunjungan berikutnya. |

Konfirmasi masuk mencatat gate_entries dan event gate_in. Selesai timbang/menunggu keluar tetap dua event audit dalam satu transaksi. Record kendaraan dipisah dari kunjungan agar riwayat kedatangan berulang tidak tertimpa. Tidak semua status transisi akan menjadi hasil GET karena transaksi selesai pada status berikutnya.

Qty/berat harus positif, kurang dari 100.000.000.000 dan maksimal 3 desimal; berat isi lebih besar dari kosong bila berat kosong dicatat. Gate out mensyaratkan berat isi. Backend mengunci baris kunjungan untuk menjaga urutan, konsistensi revisi, dan gate out satu kali. Jika aksi gagal karena koneksi, perbarui detail sebelum mengulangi; respons yang hilang tidak berarti transaksi server gagal. Konflik 409 pada Android mengambil ulang detail. Jangan melakukan koreksi dengan menghapus audit.

## Pembaruan instalasi lama

Migrasi `006_visit_stages.sql` menambah registered/waiting_exit; kunjungan lama weighed dipindah menjadi waiting_exit dan diberi event `system:migration006`. Riwayat lama tidak direka ulang. Nomor antrian, UUID, muatan, timbangan, dan gate out tetap dipertahankan. Gunakan image migrate terbaru dan deploy API/frontend sebelum mendistribusikan APK baru. Rollback API lama tidak boleh dilakukan ketika ada waiting_exit karena API lama tidak memahami status tersebut; lakukan perbaikan maju atau rencana rollback database dengan downtime/backup.

Migrasi `016_gate_to_exit_flow.sql` membuat berat timbang boleh kosong, mengisi waktu/petugas per penimbangan dari data lama, menambah tipe mobil, membuat role `checker`, dan mencabut `loads.complete` dari role `gudang`. Setelah upgrade: beri role checker ke petugas dan isi daftar tipe mobil, jika tidak muatan tidak dapat diselesaikan. Klien lama tetap dapat mengirim `/weigh` dengan dua berat, tetapi tidak dapat memilih tipe mobil sehingga perlu web/APK baru.

## Konfigurasi produksi dan batas pembuktian

Implementasi fitur tidak otomatis mengaktifkan layanan eksternal. Sebelum penggunaan produksi, isi domain/HTTPS, signing key Android, serta secret/variable GitHub deployment sesuai [deployment](deployment.md). Release APK unsigned dengan URL contoh bukan aplikasi yang siap dibagikan ke pengguna. Data master dan akun petugas juga harus diisi oleh pemilik operasional.

Aplikasi memerlukan jaringan untuk transaksi; kamera QR menggunakan Google Play services. Tidak ada antrean write offline, integrasi mesin timbang serial/Bluetooth, atau pembukaan kembali muatan final. Pembatalan sekarang tersedia dengan keputusan langsung satpam dan pemeriksaan kosong, tanpa persetujuan lanjutan; lihat [QR tetap dan gate](permanent-qr-gate.md). Token native masih dalam memori sehingga login ulang diperlukan setelah proses aplikasi mati.

Audit mencatat aktivitas yang mencapai backend dan perubahan database. Gangguan jaringan sebelum request sampai, aktivitas perangkat di luar aplikasi, dan administrator database dengan kuasa penuh tidak dapat dijamin tercatat oleh aplikasi. Rahasia/password/OTP tidak disimpan dalam log. Ukuran VPS adalah titik awal; kapasitas 100 kendaraan/hari dan 10 user bersamaan belum dibuktikan dengan load test.

Tes perangkat/emulator dan UAT perubahan ini ditunda atas permintaan pengguna. Build/typecheck/lint memeriksa konsistensi kode, bukan bukti alur lapangan sudah lulus. Saat pengujian dilanjutkan, jalankan alur langkah 7–11 dengan akun berbeda, coba penolakan timbang sebelum muat/gate sebelum timbang, duplikasi nopol aktif, revisi dengan alasan, dua petugas gate bersamaan, serta cocokkan empat sheet Excel dan audit. Gunakan database pengujian terpisah.

## Menjalankan seluruh alur melalui web

1. Buka web → pilih **Driver** pada halaman login → masukkan nomor HP kontak → Lanjut ke registrasi. Login petugas tetap menggunakan username/password pada pilihan **Petugas**.
2. Driver → **Registrasi kendaraan** → isi nopol, nama supir, ekspedisi → **Daftar dan buat QR**. Halaman kendaraan menampilkan QR tetap yang dapat diunduh sebagai SVG; belum ada antrian. Satpam membuka **Kendaraan & QR** → scan/cari nopol → konfirmasi masuk.
3. Petugas → **Operasional** → cari nopol pada tabel → menu titik tiga → **Proses kendaraan**. Alternatif: kamera, unggah gambar QR, atau tempel isi QR/UUID. Detail tetap dibatasi permission/ownership backend.
4. Gudang → **Mulai muat** → pilih barang (satuan otomatis), qty → **Simpan muatan** → pilih tipe mobil. Revisi qty membutuhkan pilihan muatan dan alasan. Checker → **Muat selesai** (perlu muatan dan tipe mobil).
5. Timbang → berat kosong opsional saat antri/muat; setelah muat selesai isi berat isi (berat kosong jika belum tercatat) → **Simpan timbang**. Netto dihitung backend bila berat kosong ada.
6. Satpam → buka kunjungan → periksa kartu **IZIN KELUAR** → **Kendaraan keluar** → konfirmasi. Waktu WIB dan snapshot nama petugas tampil setelah tersimpan.
7. Monitoring, laporan Excel, dan audit tetap tersedia. Proses bisa berpindah antara browser dan Android tanpa memindahkan data manual. Detail web memperbarui status setiap 10 detik saat terlihat, kecuali fokus sedang di formulir atau dialog konfirmasi terbuka; tombol refresh manual juga tersedia.

Nomor HP pada registrasi berasal dari formulir kontak supir, tanpa verifikasi OTP. Petugas dengan `vehicles.manage` juga dapat mendaftarkan kendaraan dan mengisi kontak. Hanya `gate_in.create` dapat membuat kunjungan saat konfirmasi masuk. Menu/tombol ditentukan permission efektif, bukan nama role.

Barang web di-cache di memori browser selama 5 menit per user; seluruh halaman katalog diambil agar dropdown tidak terpotong. Tombol **Perbarui master barang** mengabaikan cache. Logout/login ulang dan sesi berakhir membersihkan cache. Backend tetap memeriksa barang aktif dan mengambil satuan canonical ketika menyimpan.

Kamera web memerlukan secure context (HTTPS atau localhost). Pada `http://192.168.x.x`, gunakan unggah gambar QR/pencarian nopol/ID atau sediakan HTTPS. Scanner memakai [Html5Qrcode](https://scanapp.org/html5-qrcode-docs/docs/apis/classes/Html5Qrcode) dengan penghentian kamera saat komponen ditutup; QR memuat ID saja. Pengujian kamera/perangkat dan interaksi end-to-end belum dilakukan untuk perubahan web ini.

## Grafik operasional tambahan

Dashboard web juga menampilkan distribusi status normal dan pembatalan untuk kunjungan yang terdaftar hari ini (WIB), termasuk status bernilai nol. Total distribusi sama dengan kartu kendaraan hari ini. Status registrasi dan selesai timbang dapat nol karena transisinya otomatis.

Netto per ekspedisi dijumlahkan dari penimbangan hari ini (WIB), termasuk kendaraan yang mendaftar pada hari sebelumnya. Angka utama menggunakan kg, dengan ringkasan konversi ton. Kunjungan yang sedang atau sudah dibatalkan dikecualikan dari tonase. Semua ekspedisi yang memiliki penimbangan normal ditampilkan, diurutkan netto terbesar. Grafik bukan agregasi qty barang, karena satuan barang dapat berbeda. Semua widget dashboard dibaca dari satu snapshot database dan diperbarui setiap 10 detik. Tampilan mengikuti komponen Mini ERP serta tema terang/gelap, bukan menyalin tampilan video referensi.

Pengelolaan Sampah, reset password berizin, dan pilihan role/permission dengan pencarian dijelaskan di [panduan akses pengguna](trash-and-user-access.md).

Detail sesi, kontak satpam, dan upgrade dijelaskan di [registrasi supir tanpa OTP](driver-contact.md).

## QR tetap dan pembatalan

Migrasi 010 memisahkan pendaftaran kendaraan dari masuk gerbang. Alur, izin baru, kebijakan timbang batal, dan kompatibilitas QR lama dijelaskan pada [panduan QR tetap dan gate](permanent-qr-gate.md).
