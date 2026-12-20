# WhatsApp OTP — Whatsmeow

## Implementasi

Whatsmeow dipakai langsung sebagai library Go pada `apps/backend/internal/modules/whatsapp`. Kode menggunakan API publik upstream untuk pairing, koneksi dan pengiriman; tidak memodifikasi protokol/library. Versi dependency dikunci di go.mod/go.sum. Session SQL memakai store milik Whatsmeow di PostgreSQL; data bisnis tetap GORM.

`identity.OTPSender` memisahkan pembuatan/verifikasi OTP dari pengiriman. Provider nyata tidak mengembalikan kode kepada browser/Android, termasuk di development. Provider console hanya di development/test; production menolaknya saat startup.

## Mengaktifkan

1. Gunakan `OTP_PROVIDER=whatsmeow` di `.env` (default Compose).
2. Jalankan `docker compose -f compose.yaml -f compose.override.yaml up -d --build`. Command migrate menerapkan migrasi 007 dan upgrade tabel sesi library. Jangan menghapus volume.
3. Login sebagai admin melalui username/password, buka **WhatsApp OTP** (`/admin/whatsapp`). Jika menu belum terlihat, refresh halaman; role/pengguna membutuhkan `whatsapp.manage`.
4. Klik **Hubungkan / buat QR**. Pada HP nomor pengirim, buka WhatsApp → Perangkat tertaut → Tautkan perangkat → pindai QR di dashboard.
5. Tunggu status **Terhubung**. Driver di web/Android kini bisa meminta OTP melalui nomor tersebut.

Pairing tidak otomatis mengirim pesan percobaan. Pengiriman hanya dipicu oleh permintaan OTP. Gunakan nomor khusus operasional. QR pairing adalah data sensitif; jangan dibagikan. Ini berbeda dari QR kunjungan kendaraan.

Migrasi 007 menambahkan permission dan memberikan akses kepada role awal admin yang masih memiliki access.manage. Role custom/direct-permission user dapat diberi whatsapp.manage lewat pengelolaan akses. Pemeriksaan runtime berbasis permission, tidak berdasarkan nama role. Seeder tidak mereset password atau seluruh izin existing.

## Endpoint

| Endpoint                              | Aksi                                                  | Permission      |
| ------------------------------------- | ----------------------------------------------------- | --------------- |
| GET `/api/v1/admin/whatsapp`          | Status dan QR terbaru (jika sedang pairing), no-store | whatsapp.manage |
| POST `/api/v1/admin/whatsapp/connect` | Mulai pairing/reconnect; 202, poll status untuk hasil | whatsapp.manage |
| POST `/api/v1/admin/whatsapp/logout`  | Lepas perangkat atau batalkan pairing; 204            | whatsapp.manage |

Swagger mendokumentasikan ketiganya. Frontend memeriksa status setiap 3 detik saat halaman terlihat, tanpa menyimpan QR pada localStorage. QR kedaluwarsa tidak dikembalikan oleh backend. Perubahan status koneksi dicatat terpisah dari request admin.

## OTP dan kegagalan

- Enam digit, hash tersimpan, berlaku 5 menit, cooldown 60 detik, maksimal 5 kesalahan verifikasi; sekali pakai.
- Jika belum connected/paired, request OTP menghasilkan 503 dan tidak membuat challenge baru.
- Pengiriman memakai batas waktu. Bila gagal/tidak dapat dipastikan, challenge dengan hash yang sama dibatalkan; challenge baru tidak ikut terhapus. Driver meminta ulang setelah layanan pulih.
- Penerimaan pesan oleh server WhatsApp bukan bukti pesan sudah dibaca/diterima HP. Tidak ada klaim delivery receipt pada UI.
- Tidak ada fallback kode yang ditampilkan pada mode whatsmeow. Akun petugas username/password tetap dapat masuk saat WhatsApp offline.
- Tidak ada endpoint bebas kirim pesan/broadcast; modul ini hanya untuk OTP yang diminta pengguna.

## Sesi, restart, dan audit

Sesi dipakai kembali setelah restart dan backend mencoba reconnect jika sudah paired. Lock PostgreSQL mengizinkan hanya satu proses pemilik sesi; jika koneksi lock hilang, pengiriman dihentikan. Dukungan banyak replica memerlukan desain worker terpisah, belum diaktifkan.

Lepas sesi yang sudah paired membutuhkan koneksi aktif agar pencabutan benar-benar diminta ke WhatsApp. Jika gagal, sesi lokal dipertahankan. Setelah perangkat dicabut lewat HP, backend menerima event logout dan meminta pairing ulang. Kegagalan versi/protokol atau pairing yang membutuhkan fitur belum didukung ditampilkan sebagai status gagal; upgrade dependency perlu melalui build/review, bukan unduh versi baru otomatis saat runtime.

Audit merekam request admin, perubahan status dan pengiriman accepted/failed. QR, OTP, pesan, serta kunci sesi tidak ditulis pada event tersebut. Tabel sesi library sengaja tidak diberi trigger snapshot audit. Backup database berisi sesi dan harus dilindungi; restore sesi yang sama jangan diaktifkan bersamaan pada dua deployment.

## Simulasi lokal/CI

Set `OTP_PROVIDER=console`, recreate API, lalu gunakan dev_code dari respons OTP. Hanya untuk development/test. Smoke stack sudah eksplisit memakai console. Menu koneksi menunjukkan mode Simulasi; connect/logout WhatsApp dinonaktifkan. Kembali ke whatsmeow untuk pengiriman nyata.

## Status verifikasi

Build/static checks dicatat di verification.md. Pairing nomor pengirim dan pengiriman pesan nyata harus dilakukan oleh pemilik nomor melalui dashboard; belum ada nomor yang dipasangkan oleh agen. Emulator dan tes perangkat tidak dijalankan. Kasus regresi offline/failure/one-time/cooldown/no-code-exposure disiapkan untuk dijalankan nanti pada database test terpisah.

Referensi API upstream: [Whatsmeow](https://pkg.go.dev/go.mau.fi/whatsmeow), [SQL store PostgreSQL](https://pkg.go.dev/go.mau.fi/whatsmeow/store/sqlstore).
