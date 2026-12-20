# Registrasi supir tanpa OTP

Supir memilih **Driver**, mengisi nomor HP kontak, lalu mendaftarkan kendaraan (nopol, nama supir, ekspedisi). Nomor HP dinormalisasi menjadi format internasional dan disimpan pada kunjungan agar satpam dapat menghubungi supir. Tidak ada pengiriman atau verifikasi OTP, password, maupun pairing WhatsApp yang diperlukan.

## Sesi dan akses

`POST /api/v1/auth/driver/contact` menerima `{ "phone": "081234567890" }` dan mengembalikan envelope sesi `{token,user}`. Nomor juga boleh `628...` / `+628...`. Nomor **tidak terverifikasi** dan tidak dipakai untuk masuk ke akun user yang sudah ada. Akun petugas tetap login username/password.

Setiap pengisian nomor membuat sesi supir terpisah selama 8 jam. Cookie web HttpOnly dan token Android tetap digunakan. Kunjungan baru terikat ke ID sesi, bukan kepemilikan nomor HP. Dua sesi dengan nomor sama tidak saling melihat daftar/detail/muatan/timbang. Logout mencabut sesi di backend. Simpan QR sebelum logout; setelah sesi berakhir, riwayat tidak dapat dipulihkan hanya dengan mengetik nomor yang sama. Petugas tetap dapat memindai QR/cari nopol dan mengakses kunjungan sesuai izin.

Sesi supir tidak membuat user baru di daftar Users dan tidak mempunyai password. Permission dibaca ulang dari role yang ditunjuk `auth_defaults.method=driver_contact`, dengan batas kemampuan publik `visits.create`, `visits.read.own`, `expeditions.read`. Pemberian permission petugas pada role tersebut tidak dapat menaikkan akses sesi kontak. Penghapusan salah satu izin registrasi menonaktifkan entry baru; perubahan izin juga berlaku pada sesi berjalan.

Nomor kontak terlihat pada detail web/Android. Tautan telepon membuka dialer; tidak otomatis menelepon atau mengirim WhatsApp. Audit memakai actor `driver-session:<UUID>` tanpa menganggap nomor kontak sebagai user terautentikasi. JWT/cookie tidak disimpan pada snapshot audit.

## Upgrade

Migrasi `009_driver_contact_sessions.sql` menambahkan tabel sesi, audit trigger, dan relasi opsional pada kunjungan. Role default kontak disalin dari konfigurasi default OTP yang sudah ada; setup baru memakai RoleSeeder. Data user, kunjungan, audit lama, dan password tidak dihapus. Akun/sesi OTP lama tetap memakai batas kepemilikan historisnya hingga sesi berakhir; tidak dapat membaca kunjungan sesi kontak baru hanya karena nomor sama.

Endpoint OTP request/verify mengembalikan **410 Gone** tanpa membuat challenge atau mengirim pesan, termasuk ketika `.env` lama masih memakai `OTP_PROVIDER=whatsmeow`. Default konfigurasi baru adalah `OTP_PROVIDER=disabled`; integrasi WhatsApp yang sudah terpasang tetap opsional dan terpisah. Gunakan konfigurasi disabled jika tidak membutuhkan koneksi WhatsApp.

Deploy backend dan frontend bersama melalui pipeline biasa (migration berjalan sebelum container diperbarui). Android perlu APK baru; build manual dengan base URL production dan tandatangani memakai keystore yang sama. Tidak perlu menghapus volume atau mereset akun.
