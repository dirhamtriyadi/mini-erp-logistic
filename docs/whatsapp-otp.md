# Integrasi WhatsApp opsional

Login supir tidak lagi memakai OTP. Endpoint OTP request/verify sudah dinonaktifkan (410), termasuk jika Whatsmeow masih aktif. Default konfigurasi adalah `OTP_PROVIDER=disabled`. Supir mengisi nomor HP sebagai kontak satpam; lihat [registrasi tanpa OTP](driver-contact.md).

Modul Whatsmeow lama dipertahankan untuk kompatibilitas sesi/integrasi. Jika dibutuhkan, `OTP_PROVIDER=whatsmeow` mengaktifkan koneksi opsional dan menu **WhatsApp** untuk pairing, tetapi tidak mengaktifkan kembali login OTP. Tidak perlu pairing untuk operasional registrasi kendaraan. Mengaktifkan koneksi tidak mengirim pesan otomatis.

## Endpoint

| Endpoint                              | Aksi                                                  | Permission      |
| ------------------------------------- | ----------------------------------------------------- | --------------- |
| GET `/api/v1/admin/whatsapp`          | Status dan QR terbaru (jika sedang pairing), no-store | whatsapp.manage |
| POST `/api/v1/admin/whatsapp/connect` | Mulai pairing/reconnect; 202, poll status untuk hasil | whatsapp.manage |
| POST `/api/v1/admin/whatsapp/logout`  | Lepas perangkat atau batalkan pairing; 204            | whatsapp.manage |

Swagger mendokumentasikan ketiganya. Frontend memeriksa status setiap 3 detik saat halaman terlihat, tanpa menyimpan QR pada localStorage. QR kedaluwarsa tidak dikembalikan oleh backend. Perubahan status koneksi dicatat terpisah dari request admin.

## Sesi, restart, dan audit

Sesi dipakai kembali setelah restart dan backend mencoba reconnect jika sudah paired. Lock PostgreSQL mengizinkan hanya satu proses pemilik sesi; jika koneksi lock hilang, pengiriman dihentikan. Dukungan banyak replica memerlukan desain worker terpisah, belum diaktifkan.

Lepas sesi yang sudah paired membutuhkan koneksi aktif agar pencabutan benar-benar diminta ke WhatsApp. Jika gagal, sesi lokal dipertahankan. Setelah perangkat dicabut lewat HP, backend menerima event logout dan meminta pairing ulang. Kegagalan versi/protokol atau pairing yang membutuhkan fitur belum didukung ditampilkan sebagai status gagal; upgrade dependency perlu melalui build/review, bukan unduh versi baru otomatis saat runtime.

Audit merekam request admin, perubahan status dan pengiriman accepted/failed. QR, OTP, pesan, serta kunci sesi tidak ditulis pada event tersebut. Tabel sesi library sengaja tidak diberi trigger snapshot audit. Backup database berisi sesi dan harus dilindungi; restore sesi yang sama jangan diaktifkan bersamaan pada dua deployment.

## Pengujian

Smoke test sekarang memakai `OTP_PROVIDER=disabled` dan endpoint kontak supir. Tidak ada OTP yang dikirim. Pengujian lama adapter Whatsmeow tetap memeriksa implementasi library yang dipertahankan, bukan menandakan endpoint OTP aktif.
