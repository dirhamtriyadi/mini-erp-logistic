# Keputusan arsitektur

## Modular monolith dalam monorepo

Backend satu proses, database satu PostgreSQL, frontend satu Next.js, Android satu aplikasi. Pemisahan berdasarkan domain/service/transport cukup untuk tahap solo; interface repository tambahan belum diperlukan karena GORM sudah membungkus akses data. Service transaksi tidak bergantung pada Gin, sehingga dapat diuji langsung dengan PostgreSQL.

```mermaid
flowchart LR
  Android[Android Compose: Driver / Gudang / Timbang / Satpam] --> HTTPS[Caddy HTTPS]
  Browser[Admin browser] --> HTTPS
  HTTPS --> Web[Next.js]
  HTTPS --> API[Go Gin REST API]
  Web --> API
  API --> DB[(PostgreSQL)]
  API --> OTP[Whatsmeow dalam proses Go]
  OTP --> WA[WhatsApp driver]
```

## Kendaraan dan kunjungan

`vehicles` menyimpan nopol unik yang dinormalisasi (huruf kapital tanpa spasi). `visits` menyimpan kejadian kunjungan, supir, HP, ekspedisi, nomor antrian, status, dan waktu registrasi. Kendaraan sama dapat datang lagi setelah kunjungan sebelumnya keluar. Partial unique index mencegah lebih dari satu kunjungan aktif pada nopol sama.

Nomor antrian dihasilkan sequence PostgreSQL, bukan `MAX + 1`; dapat memiliki gap apabila transaksi gagal. QR berisi `{"id":"UUID-kunjungan"}` tanpa PII. QR adalah referensi data, bukan bukti autentikasi atau izin keluar.

## State machine

```mermaid
stateDiagram-v2
  [*] --> registered: driver daftar
  registered --> queued: otomatis dalam transaksi registrasi
  queued --> loading: gudang mulai
  loading --> loaded: checker, ada muatan dan tipe mobil
  loaded --> weighed: timbang isi
  weighed --> waiting_exit: otomatis dalam transaksi timbang
  waiting_exit --> exited: satpam konfirmasi
  exited --> [*]
```

Tujuh tahap dicatat dalam audit berurutan. `registered` dan `weighed` adalah tahap transisi: tidak memerlukan tombol tambahan; registrasi mengembalikan `queued`, penimbangan menyiapkan `waiting_exit`. Perubahan tahap dan audit dalam satu transaksi sehingga tidak ada keadaan setengah selesai. Migrasi 006 memperluas constraint dan memindahkan kunjungan lama `weighed` ke `waiting_exit` dengan event migrasi, tanpa mengarang tanggal kejadian lama. Client baru tetap dapat membaca `weighed` dari backend lama; deploy database dan API baru sebelum distribusi APK baru. Semua perpindahan melalui backend. Aksi tidak berurutan ditolak HTTP 409.

Transaksi GORM mengunci baris kunjungan dengan `SELECT FOR UPDATE`. Update qty, audit revisi, penimbangan, serta gate out berjalan atomik. Unique constraint penimbangan/gate out menjadi lapisan tambahan terhadap duplikasi. Retry aksi final menghasilkan konflik; klien harus mengambil ulang detail, bukan menganggap kegagalan jaringan berarti aksi belum tersimpan.

Qty dan berat memakai `NUMERIC(14,3)` di PostgreSQL. API menolak nilai negatif, nol, terlalu besar, non-finite, dan presisi lebih dari tiga desimal. Timbang kosong opsional (selama queued/loading, tanpa mengubah status); bila ada, berat isi harus lebih besar. Netto dihitung server, null tanpa berat kosong. Nilai Go/JSON memakai float64 dengan batas/pembulatan tiga desimal; jika nanti membutuhkan presisi akuntansi atau uang, gunakan decimal/string end-to-end.

Audit menyimpan actor, action, dan timestamp; revisi menyimpan qty lama/baru, alasan, serta pengguna. Aplikasi tidak menyediakan endpoint penghapusan audit. Ini bukan ledger tahan manipulasi oleh DBA: pisahkan hak akses database/arsip audit jika membutuhkan persyaratan kepatuhan lebih ketat.

## Akses dan autentikasi

- Petugas: username/password bcrypt, JWT 8 jam.
- Driver: OTP enam digit, masa berlaku lima menit, jeda kirim 60 detik, maksimal lima kesalahan per tantangan.
- Semua identitas, termasuk login OTP, adalah record `users`. Permission `visits.read.own` membatasi data ke HP terverifikasi pengguna; `visits.read` memberikan cakupan seluruh kunjungan.
- Role dinamis memiliki banyak permission, user dapat memiliki banyak role sekaligus permission langsung. Akses efektif adalah union tanpa deny override. Tidak ada bypass berdasarkan nama role. Periksa rincian di [RBAC dan seeder](rbac-and-seeders.md).
- Browser menggunakan HttpOnly cookie SameSite Strict, Secure pada produksi. Mutasi cookie diverifikasi terhadap `WEB_ORIGIN`. Native menggunakan bearer token.
- Logout menghapus sesi klien. Permission dibaca ulang dari database setiap request. Perubahan password atau status akun menaikkan `auth_version`, sehingga sesi lama tidak berlaku lagi. Token tidak menyimpan role/permission sebagai sumber otorisasi.
- Rate limiter autentikasi berada di memori dan IP yang dilihat API. Di belakang reverse proxy semua klien dapat berbagi satu limit; konfigurasi trusted proxy/rate limit di edge sebelum trafik besar. Tidak mempercayai X-Forwarded-For arbitrer.

## Development dan produksi

Development memakai bind mount source, `go run`, Next dev, serta Compose watch. Produksi memakai image multi-stage non-root. Migrasi berversi dijalankan sebagai command terpisah dan memakai advisory lock; tidak ada AutoMigrate pada startup HTTP.

CI menjalankan test backend dengan PostgreSQL, typecheck/lint/build web, serta lint/build Android sebelum publish image. Tag image adalah commit SHA. Deploy menggunakan SSH dengan known host yang telah diverifikasi, backup sebelum migrasi, lalu healthcheck. Migrasi berikutnya harus kompatibel dengan aplikasi sebelumnya supaya rollback image aman. Migrasi 003 RBAC menghapus kolom lama dan memerlukan prosedur upgrade tersendiri; lihat panduan deployment.

Referensi implementasi: [GORM row locking](https://gorm.io/docs/advanced_query.html), [Next.js installation](https://nextjs.org/docs/app/getting-started/installation), [shadcn Next.js](https://ui.shadcn.com/docs/installation/next), [Google Code Scanner](https://developers.google.com/ml-kit/vision/barcode-scanning/code-scanner).

## Modular monolith dan audit

Kode bisnis berada di `internal/modules/{identity,catalog,visits,reporting,audit}`. Masing-masing modul memiliki model/DTO/route/handler dan service bila diperlukan. `internal/httpapi` merangkai modul; `internal/platform` berisi infrastruktur bersama. Detail di [backend-modules.md](backend-modules.md).

Audit sistem memakai event request dan trigger PostgreSQL untuk snapshot perubahan atomik. Log bersifat append-only terhadap DML biasa; kemampuan DBA/schema owner tetap harus dibatasi secara operasional. Lihat [audit-log.md](audit-log.md).
