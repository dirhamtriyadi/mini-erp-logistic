# Backend per modul bisnis

Mini ERP menggunakan modular monolith: satu binary Go dan satu PostgreSQL, dengan kode fitur dikelompokkan berdasarkan kebutuhan bisnis.

```text
apps/backend/
  cmd/api/main.go
  migrations/                 # SQL berurutan, di-embed saat build
  seeders/                    # Registry inisialisasi
  internal/
    modules/
      identity/               # Login/OTP, user, role, permission, sesi
        model.go
        dto.go
        routes.go
        handler.go
        service.go
        auth.go
        authorization.go
        ratelimit.go
      catalog/                # Barang dan ekspedisi
        model.go
        dto.go
        routes.go
        handler.go
      visits/                 # Kendaraan, muat, timbang, gate-out, audit kunjungan
        model.go
        dto.go
        routes.go
        handler.go
        service.go
        service_test.go
      reporting/              # Dashboard dan Excel
        dto.go
        routes.go
        handler.go
      audit/                  # Pencarian/detail audit sistem
        model.go
        routes.go
        handler.go
    platform/
      database/               # GORM, migrasi
      httpx/                  # Validation, pagination, helper HTTP bersama
      response/               # Kontrak JSON
      audittrail/             # Request logging, koneksi dan identitas pelaku
      apperror/               # Error bisnis lintas modul
    httpapi/                  # Composition root + middleware sistem + integration tests
    testutil/
  docs/                       # Swagger generated
```

Model, DTO, route, handler, dan service fitur berada **dalam satu folder modul**, dengan file terpisah agar mudah dibaca. Tidak perlu lagi mencari model di folder global `domain` dan service di folder global `service`.

Contoh mengubah muatan: buka `modules/visits/{model.go,dto.go,handler.go,service.go,routes.go}`. Perubahan akses pengguna berada di `modules/identity`. Reporting tidak memiliki model persistennya sendiri karena membaca agregat data kunjungan. Catalog memakai GORM langsung untuk CRUD sederhana; tambahkan `service.go` lokal bila aturan bisnis berkembang.

`httpapi.New()` hanya merangkai modul, middleware, dan Swagger. Setiap modul mendaftarkan route lewat `RegisterRoutes`. Handler mengambil koneksi request melalui `httpx.DB()` agar trigger database memakai identitas audit yang benar. **Jangan memakai koneksi global baru untuk mutasi di dalam handler**, karena itu memutus atribusi request.

Model lintas modul diimpor secara eksplisit: kunjungan menggunakan `catalog.Item`, `catalog.Expedition`, dan user dari `identity`. Hindari dependensi melingkar. Helper teknis umum tinggal di `platform`, bukan tempat memindahkan kembali aturan bisnis.

Untuk fitur baru:

1. Buat folder `internal/modules/nama_fitur` dan file yang diperlukan.
2. Tambahkan `RegisterRoutes` di composition root.
3. Tambahkan migrasi tabel dan trigger audit melalui migration baru; semua tabel bisnis baru harus terdaftar untuk pencatatan perubahan.
4. Tambahkan permission/seeder bila diperlukan tanpa mengubah grants role lama diam-diam.
5. Tambahkan anotasi Swagger, jalankan `make swagger`, lalu uji aturan bisnis dan akses.

Modul `whatsapp` memiliki `store.go` (migrasi session store), `service.go` (lifecycle koneksi/pairing dan pengiriman OTP), serta `routes.go` (endpoint admin dengan RBAC). Modul identity menerima interface `OTPSender`; composition root menghubungkan instance Whatsmeow. Schema sesi library tidak memakai GORM AutoMigrate atau trigger snapshot audit karena berisi material sesi sensitif.
