# RBAC dinamis dan seeder

## Struktur backend

```text
apps/backend/
  cmd/api/main.go
  migrations/
    embed.go
    001_initial.sql
    002_gate_out_actor_name.sql
    003_dynamic_rbac.sql
    004_user_soft_delete.sql
    005_activity_log.sql
  seeders/
    database_seeder.go
    permission_seeder.go
    role_seeder.go
    admin_seeder.go
  internal/
    modules/{identity,catalog,visits,reporting,audit}/
    platform/{database,httpx,response,audittrail,apperror}/
    httpapi/
```

Migrasi berada di root backend, di-embed ke binary oleh package `migrations`, lalu dijalankan runner GORM dengan transaksi dan advisory lock. Command HTTP, migrate, dan seed memakai entrypoint `cmd/api`.

## Menambah seeder

Buat `apps/backend/seeders/item_seeder.go`:

```go
package seeders

import (
    "mini-erp/backend/internal/modules/catalog"
    "gorm.io/gorm"
    "gorm.io/gorm/clause"
)

func ItemSeeder(db *gorm.DB) error {
    rows := []catalog.Item{
        {Code: "BARANG-A", Name: "Barang A", Unit: "Karton", Active: true},
    }
    return db.Clauses(clause.OnConflict{
        Columns: []clause.Column{{Name: "code"}},
        DoNothing: true,
    }).Create(&rows).Error
}
```

Daftarkan `{"ItemSeeder", ItemSeeder}` di `Registry()` dalam `database_seeder.go`. Urutan registry menentukan dependensi: PermissionSeeder → RoleSeeder → AdminSeeder. Semua seeder dijalankan dalam satu transaksi dengan lock; jika satu gagal, perubahan dari run tersebut dibatalkan. Memilih nama seeder hanya menjalankan seeder tersebut, bukan otomatis menjalankan dependensinya.

```bash
cd apps/backend
go run ./cmd/api migrate
go run ./cmd/api seed
go run ./cmd/api seed --list
go run ./cmd/api seed ItemSeeder
```

Di Docker development: `docker compose run --rm seed` atau `docker compose run --rm seed go run ./cmd/api seed PermissionSeeder`. Produksi: `docker compose --env-file .env -f compose.production.yaml run --rm seed`.

Credential awal berada di `admin_seeder.go`: username `admin`, password `SetupAdmin123!`. Seeder meng-hash password dengan bcrypt sebelum insert. Environment hanya memuat konfigurasi layanan/secrets, bukan credential login awal.

Seeder bawaan memakai insert-if-absent: tidak mereset password, tidak memasang ulang role user yang dicabut, dan tidak mengubah permission role yang sudah diedit. Menambah permission ke katalog tidak otomatis memberikannya ke role yang sudah ada; atur melalui UI/API. Role yang di-soft-delete tidak dibuat ulang atau dipulihkan oleh seed. Seed tetap dipakai untuk inisialisasi, bukan sinkronisasi kebijakan runtime.

## Relasi akses

```mermaid
erDiagram
  users ||--o{ user_roles : has
  roles ||--o{ user_roles : assigned
  roles ||--o{ role_permissions : grants
  permissions ||--o{ role_permissions : granted
  users ||--o{ user_permissions : direct
  permissions ||--o{ user_permissions : granted
```

Permission efektif = union semua permission dari role user dan direct permission. User dapat mempunyai nol, satu, atau banyak role. Tidak ada wildcard, pengecualian nama admin, atau prioritas deny. Mencabut direct permission tidak menghilangkan akses jika role masih memberikannya; mencabut role tidak menghilangkan direct permission.

Backend memuat akses terbaru setiap request, termasuk pada JWT yang diterbitkan sebelum akses diubah. UI memakai `user.permissions` untuk kontrol tampilan, tetapi backend tetap sumber otorisasi. Frontend mengambil sesi ulang setiap 10 detik; Android saat refresh/aksi berikutnya. Untuk menonaktifkan seluruh akses akun, nonaktifkan user; ganti password atau perubahan status akun membatalkan token sebelumnya melalui `auth_version`.

Role bawaan (`admin`, `gudang`, `checker`, `timbang`, `satpam`, `driver`) hanya data awal dari seeder. Buat nama role sendiri, ubah grants, atau berikan permission langsung melalui menu **Users** dan **Roles**. Permission `access.manage` memberi wewenang mengelola user, seluruh role, serta pemberian/pencabutan permission yang tersedia. Pemilik permission ini dapat memberikan akses administratif; perlakukan sebagai otoritas pengelola akses. Tidak ada perlindungan last-admin: hindari mencabut seluruh pemilik `access.manage` sekaligus.

Role `checker` bawaan: `visits.read`, `loads.complete`, `vehicle_types.read`, `items.read`, `expeditions.read`, `vehicles.read` (untuk scan QR). Role `gudang` tidak lagi memiliki `loads.complete`. `vehicle_types.read` dimiliki gudang, checker, timbang, satpam, admin; `vehicle_types.manage` hanya admin. Migration 016 menerapkan perubahan ini pada instalasi lama (role custom bernama `checker` yang sudah ada tidak diubah); pemberian role checker ke user dilakukan admin.

## Identitas OTP dan ownership

Login OTP pertama membuat user dengan nomor HP unik dan role default yang ditunjuk `auth_defaults(method='otp')`. Role default ditentukan data seeder, bukan pemeriksaan nama role pada endpoint. Login ulang tidak memberikan kembali role yang pernah dicabut. Role yang dipakai `auth_defaults` tidak dapat dihapus sebelum konfigurasi default dialihkan, karena foreign key RESTRICT.

`visits.read` dapat membaca semua kunjungan. `visits.read.own` hanya membaca data yang HP-nya sama dengan HP user terverifikasi; akun tanpa HP tidak mendapatkan data kunjungan sendiri. `visits.create` juga membutuhkan HP terverifikasi. Permission operasional seperti `weighings.create` mengizinkan aksi itu secara independen; untuk navigasi/pencarian di klien berikan juga `visits.read` dan permission master yang diperlukan.

Permission key adalah kontrak fitur, misalnya `loads.revise`. Role/grants dapat berubah tanpa mengubah kode. Menambah key permission baru ke database tidak membuat fitur baru secara otomatis: endpoint baru harus memeriksa key tersebut dengan `auth.RequireAny("key")`. Katalog permission (key dan nama) dikelola melalui kode, seeder, atau migrasi; API hanya menyediakan GET daftar/detail. Menambah, mengedit, dan menghapus permission tidak tersedia melalui aplikasi, bahkan untuk admin. Tambahkan permission fitur baru di `seeders/permission_seeder.go` bersama pemeriksaan endpoint. Seeder bersifat insert-only untuk key baru; perubahan katalog existing harus melalui migrasi yang ditinjau.

## Upgrade database lama

Jalankan migrasi 003 lalu seed. Migrasi memetakan `users.role` lama ke tabel many-to-many dan grant ekuivalen, mempertahankan password, lalu menghapus kolom role statis. Password admin yang sudah ada tidak ditimpa oleh credential default. Session lama perlu login ulang. Migrasi ini tidak kompatibel dengan image backend sebelum RBAC; panduan deployment menjelaskan batas rollback.

## Manajemen akses pada web

Sidebar menyediakan dua menu terpisah: **Users** dan **Roles**. Masing-masing menampilkan tabel dengan pencarian, sorting, ukuran halaman, pagination, detail, tambah, edit, dan konfirmasi hapus. Users juga menyediakan filter status. Keduanya memerlukan permission `access.manage`.

Edit user memisahkan penyimpanan profil (nama/status) dan akses (roles/permissions langsung), sesuai endpoint backend yang terpisah. Pembuatan user dapat langsung menyertakan keduanya. Username ditetapkan saat pembuatan; perubahan password dilakukan melalui menu akun. Pilihan permission tersedia pada form role dan akses user; tidak ada menu CRUD Permissions.

Implementasi frontend berada di `apps/frontend/src/features/access/{users-page,roles-page}.tsx`; tabel dan kontrol daftar bersama berada di `resource-page.tsx`. Daftar dimuat mandiri, sementara pilihan role/permission dimuat saat form dibuka.

### Navigasi dan aksi tabel

Daftar user tersedia di `/admin/users` dan daftar role di `/admin/roles`. Tambah data membuka `/admin/{users|roles}/new`; Edit membuka `/admin/{users|roles}/{id}/edit`. URL edit bisa dibuka langsung atau di-refresh, tetap memerlukan sesi dan permission `access.manage`. Setelah penyimpanan berhasil, pengguna kembali ke daftar.

Kolom Aksi berisi menu titik tiga (dropdown/kebab menu): Detail membuka modal, Edit menuju halaman edit, dan Hapus membuka dialog konfirmasi. Error penghapusan ditampilkan dalam dialog tanpa menutupnya. Kolom No. berlanjut berdasarkan pagination. Pola menu, modal detail, dan numbering juga dipakai pada tabel antrian kendaraan serta audit aktivitas.

## Sampah dan reset password

Lihat [panduan Sampah dan akses pengguna](trash-and-user-access.md) untuk permission baru, pemulihan, hapus permanen, reset password, serta multi-select combobox yang mengambil seluruh halaman role/permission.
