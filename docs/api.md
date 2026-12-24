# REST API v1

Base path `/api/v1`. Semua respons JSON menggunakan kontrak di bawah. Native dan Swagger memakai `Authorization: Bearer TOKEN`; browser memakai cookie HttpOnly. Akses efektif dibaca dari database pada setiap request: gabungan permission semua role dan permission langsung user.

## Swagger

- UI development: http://localhost:8080/swagger/index.html
- Spesifikasi: http://localhost:8080/swagger/doc.json
- Produksi: `https://DOMAIN/swagger/index.html` melalui Caddy.
- Source anotasi: `apps/backend/internal/modules` (dan health di `internal/httpapi`); hasil generated Swagger **2.0**: `apps/backend/docs/{docs.go,swagger.json,swagger.yaml}`.
- Regenerasi dari root: `make swagger`. Commit ketiga generated file bersama perubahan handler; CI menolak dokumentasi yang belum diregenerasi.

Login lewat `POST /auth/login`, salin `data.token`, klik **Authorize**, lalu isi `Bearer TOKEN`. Set `API_PUBLIC_ORIGIN=http://localhost:8080` ketika menjalankan API langsung di host agar login dari Swagger lolos pemeriksaan origin. Docker development sudah mengaturnya; produksi memakai origin domain yang sama dengan `WEB_ORIGIN`.

## Kontrak respons

Create mengembalikan **201** dengan header `Location` menuju detail resource. GET/detail dan update mengembalikan **200** dengan data terbaru. DELETE sukses mengembalikan **204 tanpa body**; DELETE ulang resource yang hilang menghasilkan 404. Password change/logout juga 204. Semua respons aplikasi membawa header `X-Request-ID`; respons JSON juga menyertakan `request_id` yang sama.

```json
{
  "success": true,
  "message": "Created",
  "data": {
    "id": 12,
    "code": "A",
    "name": "Barang A",
    "unit": "Karton",
    "active": true
  },
  "request_id": "72e0a78a-852d-48fb-92db-28f52b1749bc"
}
```

Error tidak mengandung data database/internal stack:

```json
{
  "success": false,
  "message": "Input tidak memenuhi validasi",
  "error": {
    "code": "VALIDATION_ERROR",
    "details": { "name": ["Tidak memenuhi aturan required"] }
  },
  "request_id": "72e0a78a-852d-48fb-92db-28f52b1749bc"
}
```

`error.details` bersifat opsional, berisi array pesan per field JSON jika relevan. Gunakan HTTP status dan `error.code` untuk logika klien; jangan bergantung pada teks pesan. Export XLSX dan aset/spesifikasi Swagger mengikuti format masing-masing, bukan envelope JSON aplikasi.

| HTTP | Error code             | Kondisi                                                           |
| ---- | ---------------------- | ----------------------------------------------------------------- |
| 400  | BAD_REQUEST            | JSON/ID/query salah, field JSON tidak dikenal                     |
| 401  | UNAUTHENTICATED        | Sesi/login/OTP tidak valid                                        |
| 403  | FORBIDDEN              | Permission atau origin ditolak                                    |
| 404  | NOT_FOUND              | Resource/route hilang atau kunjungan bukan milik user             |
| 405  | METHOD_NOT_ALLOWED     | Method tidak tersedia pada route                                  |
| 409  | CONFLICT               | Duplikat, resource masih direferensikan, transisi status salah    |
| 413  | PAYLOAD_TOO_LARGE      | Body lebih dari 1 MiB                                             |
| 415  | UNSUPPORTED_MEDIA_TYPE | Endpoint JSON tidak menerima Content-Type selain application/json |
| 422  | VALIDATION_ERROR       | Validasi input atau aturan bisnis gagal                           |
| 429  | RATE_LIMITED           | Batas autentikasi/OTP; lihat Retry-After                          |
| 500  | INTERNAL_ERROR         | Kesalahan server                                                  |
| 503  | SERVICE_UNAVAILABLE    | Database healthcheck atau pengiriman OTP tidak tersedia           |

Body harus satu objek JSON. Array/null root, JSON bertumpuk, dan properti tidak dikenal ditolak. PATCH menerima field opsional tetapi minimal satu perubahan harus dikirim; nilai `false` tetap diproses. PUT role/access mengganti seluruh relasi; array kosong menghapus grants terkait.

## Pagination, sorting, pencarian, filter

Semua endpoint koleksi di tabel berikut menerima parameter yang sama:

| Parameter  | Default     | Aturan                                                                            |
| ---------- | ----------- | --------------------------------------------------------------------------------- |
| `page`     | 1           | Integer 1–1.000.000                                                               |
| `per_page` | 50          | Integer 1–100                                                                     |
| `sort_by`  | Per koleksi | Satu field dari allowlist                                                         |
| `order`    | Per koleksi | `asc` atau `desc`                                                                 |
| `q`        | kosong      | Pencarian literal case-insensitive, maksimal 100 byte; `%` dan `_` bukan wildcard |

Parameter tidak dikenal/berulang dan nilai tidak valid menghasilkan 400, bukan diam-diam diabaikan. Sorting menggunakan kolom yang dipetakan server dan ID sebagai pembanding kedua untuk hasil yang stabil. Count dan data satu halaman dibaca dalam snapshot PostgreSQL yang sama; perubahan data di antara request halaman tetap dapat menggeser offset.

| Koleksi                  | `sort_by`                                                | Default         | Filter tambahan / pencarian                   |
| ------------------------ | -------------------------------------------------------- | --------------- | --------------------------------------------- |
| `/items`                 | id, code, name, unit, active                             | name asc        | `active=true/false`; q nama/kode              |
| `/expeditions`           | id, name, phone                                          | name asc        | q nama/telepon                                |
| `/vehicle-types`         | id, name, active                                         | name asc        | `active=true/false`; q nama                   |
| `/visits`                | id, queue_number, driver_name, status, created_at, plate | created_at desc | `status`, `from`, `to`; q nopol/supir/antrian |
| `/admin/permissions`     | id, key, name                                            | key asc         | q key/nama                                    |
| `/admin/roles`           | id, name                                                 | name asc        | q nama                                        |
| `/admin/users`           | id, name, username, active                               | id asc          | `active=true/false`; q nama/username          |
| `/visits/{id}/audit`     | id, action, created_at                                   | id asc          | q action                                      |
| `/visits/{id}/revisions` | id, created_at, old_qty, new_qty                         | id asc          | q alasan                                      |

Filter tanggal kunjungan memakai `YYYY-MM-DD`, timezone Asia/Jakarta, `to` inklusif. Status: lihat "Tahapan kunjungan V1". `/items` mencakup aktif/nonaktif jika tidak difilter; dropdown operasional menggunakan `active=true`.

```http
GET /api/v1/visits?page=2&per_page=25&sort_by=created_at&order=desc&status=queued&q=B123
```

```json
{
  "success": true,
  "message": "OK",
  "data": [{ "id": "UUID-kunjungan" }],
  "meta": {
    "page": 2,
    "per_page": 1,
    "total": 3,
    "total_pages": 3,
    "from": 2,
    "to": 2,
    "has_next": true,
    "has_previous": true,
    "sort_by": "id",
    "order": "asc"
  },
  "links": {
    "first": "/api/v1/visits?page=1&per_page=1&sort_by=id&order=asc",
    "last": "/api/v1/visits?page=3&per_page=1&sort_by=id&order=asc",
    "next": "/api/v1/visits?page=3&per_page=1&sort_by=id&order=asc",
    "previous": "/api/v1/visits?page=1&per_page=1&sort_by=id&order=asc"
  },
  "request_id": "72e0a78a-852d-48fb-92db-28f52b1749bc"
}
```

Contoh respons disederhanakan untuk halaman 2 berukuran 1. Link relatif mempertahankan seluruh filter. Halaman kosong mengembalikan `data: []`, `from: 0`, `to: 0`; jika total nol maka `total_pages: 0`. Halaman melewati total tetap 200 dengan array kosong.

## Endpoint dan izin

Detail lengkap payload, schema, parameter dan izin tersedia di Swagger.

| Resource             | Endpoint                                                                    | Perilaku / permission                                                                |
| -------------------- | --------------------------------------------------------------------------- | ------------------------------------------------------------------------------------ |
| Sesi                 | POST `/auth/login`, `/auth/otp/request`, `/auth/otp/verify`, `/auth/logout` | Login/OTP mengembalikan `data.token` dan `data.user`                                 |
| User sendiri         | GET `/me`, POST `/me/password`                                              | Terautentikasi; password change membatalkan semua token lama                         |
| Barang               | GET `/items`, `/items/{id}`                                                 | `items.read` atau `items.manage`                                                     |
| Barang               | POST `/admin/items`; PATCH, DELETE `/admin/items/{id}`                      | `items.manage`; delete memindahkan ke Sampah; histori tetap tersedia                 |
| Ekspedisi            | GET `/expeditions`, `/expeditions/{id}`                                     | `expeditions.read` atau `expeditions.manage`                                         |
| Ekspedisi            | POST `/admin/expeditions`; PATCH, DELETE `/admin/expeditions/{id}`          | `expeditions.manage`; delete memindahkan ke Sampah; purge referensi menghasilkan 409 |
| Kunjungan            | GET `/visits`, `/visits/{id}`                                               | `visits.read` atau `visits.read.own`                                                 |
| Registrasi           | POST `/visits`                                                              | `visits.create` + HP terverifikasi; 201 Visit                                        |
| Mulai/selesai muat   | POST `/visits/{id}/start`, `/complete`                                      | `loads.start`, `loads.complete`; 200 Visit. Complete perlu muatan dan tipe mobil     |
| Tipe mobil kunjungan | PUT `/visits/{id}/vehicle-type`                                             | `loads.add`; `{vehicle_type_id}`, hanya `loading`; tipe tidak aktif 404              |
| Tipe mobil           | GET `/vehicle-types`, `/vehicle-types/{id}`                                 | `vehicle_types.read` atau `vehicle_types.manage`                                     |
| Tipe mobil           | POST `/admin/vehicle-types`; PATCH, DELETE `/admin/vehicle-types/{id}`      | `vehicle_types.manage`; delete ke Sampah (`/admin/trash/vehicle_types`)              |
| Muatan               | POST `/visits/{id}/loads`                                                   | `loads.add`; 201 Load                                                                |
| Muatan               | GET `/visits/{id}/loads/{load}`                                             | Permission baca kunjungan; ownership diperiksa                                       |
| Revisi               | PATCH `/visits/{id}/loads/{load}`                                           | `loads.revise`; qty + alasan, 200 Visit terbaru                                      |
| Timbang kosong       | POST `/visits/{id}/weigh-empty`                                             | `weighings.create`; `{empty_weight}`, `queued`/`loading`; 201, 409 jika sudah ada    |
| Timbang isi          | POST `/visits/{id}/weigh`                                                   | `weighings.create`; `{loaded_weight, empty_weight?}`, `loaded`; 201 Weighing         |
| Timbang              | GET `/visits/{id}/weighing`                                                 | Permission baca kunjungan; ownership diperiksa                                       |
| Keluar               | POST `/visits/{id}/exit`                                                    | `gate_out.create`; 200 Visit dengan snapshot nama satpam                             |
| Audit                | GET `/visits/{id}/audit`, `/revisions`                                      | `audit.read`; masing-masing koleksi paginated                                        |
| Monitoring           | GET `/admin/dashboard`                                                      | `dashboard.read`; counts dan agregat harian, bukan koleksi pagination                |
| Laporan              | GET `/admin/report.xlsx?from=...&to=...`                                    | `reports.export`; file XLSX                                                          |
| Permission           | GET `/admin/permissions`; GET `/admin/permissions/{id}`                     | `access.manage`; katalog read-only, dikelola kode/seeder/migrasi                     |
| Role                 | GET, POST `/admin/roles`; GET, PUT, DELETE `/admin/roles/{id}`              | `access.manage`; PUT name + permission_ids                                           |
| User                 | GET, POST `/admin/users`; GET, PATCH, DELETE `/admin/users/{id}`            | `access.manage`; delete memakai soft delete, mempertahankan referensi histori        |
| Akses user           | PUT `/admin/users/{id}/access`                                              | `access.manage`; role_ids + permission_ids langsung                                  |
| Health               | GET `/healthz` (di luar prefix API)                                         | 200 jika database dapat dihubungi, selain itu 503                                    |

`visits.read.own` hanya melihat kunjungan dengan HP user terverifikasi; filter dan total pagination juga dibatasi kepemilikan. Akun tanpa HP mendapat daftar kosong. State machine tetap mengatur urutan bisnis. Kunjungan/muatan historis tidak menyediakan DELETE generik karena histori audit harus dipertahankan.

Password baru 8–72 karakter dan maksimum 72 byte. Seeder tidak mengaktifkan kembali admin yang sudah dihapus. User yang dihapus tidak bisa login dan token lamanya ditolak.

## Migrasi dari respons sebelumnya

Kontrak berubah dari objek/array langsung menjadi envelope. Seluruh client Next.js, Kotlin/Retrofit, dan smoke test sudah disesuaikan. Client eksternal perlu membaca `data`, `meta.total`, dan `error.code`. Audit events dan revisi sekarang endpoint terpisah. POST muatan/timbang kini 201 dengan resource yang dibuat; ambil detail kunjungan untuk tampilan lengkap. Jalankan migrasi (termasuk `004_user_soft_delete.sql`) sebelum menjalankan backend baru.

## Audit aktivitas sistem

`GET /admin/activity-logs` dan `GET /admin/activity-logs/{log}` memerlukan `audit.read`. Koleksi mendukung pagination/sorting serta filter pelaku, resource, status HTTP, tanggal, kind, dan request ID. Schema payload dan parameter tersedia di Swagger. Tidak ada mutasi histori melalui API. Lihat [audit-log.md](audit-log.md) untuk cakupan, redaksi kredensial, jaminan transaksi, dan batas pencatatan.

## Tahapan kunjungan V1

Status filter: `registered`, `queued`, `loading`, `loaded`, `weighed`, `waiting_exit`, `exited`. Registrasi mengembalikan kunjungan `queued`; weighed dan waiting_exit dicatat atomik saat penimbangan. Gate out menerima kunjungan lengkap yang menunggu keluar. Jalankan migrasi 006 sebelum API baru. XLSX memuat Kunjungan, Muatan, Revisi, Riwayat, dengan maksimum 31 tanggal inklusif (WIB). Lihat [alur bisnis](business-workflow.md).

`empty_weight`, `loaded_weight`, `net_weight`, `empty_weighed_by/at`, `loaded_weighed_by/at` pada Weighing dapat `null`. `empty_weight` yang berbeda dari berat kosong tercatat menghasilkan 409; `loaded_weight` tidak lebih besar dari berat kosong menghasilkan 422. Exit mensyaratkan `loaded_weight`. Visit menyertakan `vehicle_type_id`, `vehicle_type_name_at_load`, dan `vehicle_type` (nama mengikuti snapshot). Migrasi 016 wajib sebelum API baru.

## WhatsApp OTP

GET `/admin/whatsapp`, POST `/admin/whatsapp/connect`, POST `/admin/whatsapp/logout` membutuhkan `whatsapp.manage`. Connect mengembalikan 202; poll GET untuk status/QR. Logout perangkat mengembalikan 204. QR pairing bersifat sensitif, kedaluwarsa, dan respons no-store. Provider whatsmeow tidak mengembalikan kode OTP kepada client; dev_code hanya untuk provider console development/test. Lihat [WhatsApp OTP](whatsapp-otp.md).

## Sampah dan reset password

Migrasi `008_trash_and_password_reset.sql` menambahkan soft delete role/barang/ekspedisi. [Kontrak API, permission dan perilaku Sampah/reset password](trash-and-user-access.md).
