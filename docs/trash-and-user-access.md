# Sampah dan pengelolaan akses pengguna

## Cakupan

User, role, barang, dan ekspedisi memakai soft delete (`deleted_at`). DELETE biasa memindahkan data ke Sampah. Data ini tidak muncul pada daftar aktif, lookup pilihan, atau transaksi baru. Detail transaksi dan laporan lama tetap memuat barang/ekspedisi yang sudah dihapus. Kunjungan, muatan, penimbangan, gate out, revisi, audit, dan katalog permission tidak menjadi objek penghapusan di Sampah.

Nama role, username, dan kode barang tetap dicadangkan selama berada di Sampah. Pulihkan data lama jika ingin menggunakannya kembali. Akun sendiri dan role default untuk onboarding OTP tidak dapat dihapus. Soft delete role menghentikan akses dari role tersebut; relasi disimpan sehingga pemulihan mengembalikan grant role. Pemulihan user mempertahankan status aktif/nonaktif sebelumnya dan menaikkan auth_version: token sebelum dihapus tidak hidup kembali.

## Penggunaan web

Menu **Sampah** menampilkan pilihan Users, Roles, Barang, atau Ekspedisi sesuai permission. Tersedia pencarian nama, sorting, ukuran halaman, penomoran, serta pagination.

- Menu titik tiga: Pulihkan atau Hapus permanen satu data.
- Checkbox: Pulihkan terpilih atau Hapus permanen terpilih, maksimal 100 data. Pilihan dibersihkan ketika filter/halaman berganti. Checkbox header memilih satu halaman yang terlihat.
- Pulihkan semua: seluruh data Sampah pada jenis yang dipilih, termasuk data di luar halaman/pencarian. Dialog menjelaskan cakupannya sebelum dijalankan.
- Hapus permanen selalu memerlukan pilihan ID eksplisit dan konfirmasi. Tidak ada hapus permanen seluruh Sampah tanpa seleksi.

Operasi massal berjalan atomik dalam transaksi dengan row lock. Jika satu ID sudah berubah status, tidak ditemukan, atau masih direferensikan saat purge, seluruh operasi dibatalkan. Tidak ada purge berantai terhadap transaksi. Role yang masih terhubung ke user tidak dapat dipurge; ubah akses user terkait terlebih dahulu. Foreign key melindungi barang/ekspedisi/user yang dipakai riwayat bisnis. Restore dan purge tetap dicatat oleh audit trigger, bersama request dan pelakunya.

## Permission dan API

Semua endpoint berada di `/api/v1`.

| Endpoint                                  | Permission tambahan            | Body                                                       |
| ----------------------------------------- | ------------------------------ | ---------------------------------------------------------- |
| GET `/admin/trash/{resource}`             | `trash.read`                   | query page, per_page, q, sort_by=id/name/deleted_at, order |
| POST `/admin/trash/{resource}/restore`    | `trash.read` + `trash.restore` | `{"ids":[1,2]}` atau `{"all":true}`                        |
| POST `/admin/trash/{resource}/purge`      | `trash.read` + `trash.purge`   | `{"ids":[1,2]}`                                            |
| POST `/admin/users/{user}/reset-password` | `users.reset_password`         | `{"new_password":"password-baru"}`                         |

Setiap operasi juga memerlukan permission pengelolaan asal: `access.manage` untuk users/roles/reset password, `items.manage` untuk barang, `expeditions.manage` untuk ekspedisi, `vehicle_types.manage` untuk tipe mobil. Permission dapat diberikan melalui role atau langsung pada user. Permission khusus tidak memberikan akses pengelolaan sumber daya secara otomatis.

Resource Sampah hanya menerima `users`, `roles`, `items`, `expeditions`, `vehicle_types`. GET memakai envelope/pagination standar; mutasi sukses mengembalikan `data.affected`. Reset password mengembalikan 204. Swagger memuat endpoint dan DTO ini.

## Reset password

Di Users → titik tiga → **Reset password**, operator berizin mengisi password baru dan konfirmasinya. Minimum 8 karakter dan maksimum 72 byte. Semua sesi lama target langsung tidak valid. Password disimpan dengan bcrypt dan tidak dikembalikan API maupun disimpan dalam audit; audit hanya mencatat bahwa credential berubah. Reset ini tidak mengaktifkan kembali user nonaktif atau memulihkan user terhapus. Akun driver khusus OTP tidak menerima reset password; mereka tetap login melalui OTP WhatsApp.

## Form role dan permission

Form user memisahkan informasi akun dan pengaturan akses dalam panel responsif. Role, permission langsung, serta permission di form role menggunakan multi-select combobox dengan pencarian, navigasi keyboard, jumlah pilihan, dan chip pilihan yang bisa dilepas. Ringkasan akses efektif dapat dibuka untuk melihat gabungan permission role dan langsung.

Pilihan mengambil seluruh halaman API dengan ukuran 100, urutan ID stabil, dan deduplikasi ID. UI menunggu seluruh pengambilan selesai dan menonaktifkan simpan ketika gagal, sehingga daftar parsial tidak disajikan seolah lengkap. Batas jumlah assignment mengikuti validator server (100 role dan 200 permission per perubahan), bukan batas jumlah pilihan yang ditampilkan.

## Migrasi

Jalankan `008_trash_and_password_reset.sql` sebelum memuat backend baru. Seeder memasukkan permission baru untuk instalasi baru. Migrasi menambahkan permission ke role admin lama hanya jika role tersebut belum dihapus dan masih memiliki `access.manage`; custom role harus diberi permission secara eksplisit. Password akun yang sudah ada tidak diubah. Seeder tidak menghidupkan kembali role yang di-soft-delete.

Pengujian regresi disiapkan dalam `internal/httpapi/trash_reset_test.go`: pagination Sampah, seleksi invalid, rollback batch, pemeliharaan detail histori, referensi purge, izin reset, audit tanpa credential, dan token setelah restore. Pengujian perilaku ditunda sesuai arahan pengguna; lihat verification.md untuk pemeriksaan yang benar-benar dijalankan.
