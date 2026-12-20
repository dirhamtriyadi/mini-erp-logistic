# Mini ERP — monorepo operasional logistik

Implementasi awal untuk developer solo: Go/Gin REST API, PostgreSQL + GORM, Next.js + shadcn/ui + Zod + React Hook Form, dan satu aplikasi Android Kotlin/Jetpack Compose berdasarkan permission. GitHub Actions dipilih untuk CI/CD.

Versi project mengikuti `VERSION`. Aturan rilis dan audit tag lama tersedia di [panduan versioning](docs/versioning.md).

## Struktur

```text
apps/
  backend/
    cmd/api/                 # HTTP server, command migrate dan seed
    migrations/              # SQL berversi + embed.go
    seeders/                 # Registry seeder + permission, role, admin
    internal/
      modules/
        identity/            # Model, DTO, routes, handler, service auth/RBAC
        catalog/             # Model, DTO, routes, handler barang/ekspedisi
        visits/              # Model, DTO, routes, handler, service operasional
        reporting/           # Dashboard dan Excel
        audit/               # Model, routes, handler audit sistem
      platform/              # Database, HTTP helpers, response, audit middleware
      httpapi/               # Composition root dan integration tests
    docs/                    # Generated Swagger JSON, YAML, Go
    Dockerfile               # Target dev, build, runtime
  frontend/
    src/app/                 # Next.js App Router dan proxy API development
    src/features/            # Auth, dashboard, master data
    src/components/ui/       # Komponen shadcn/ui yang dimiliki project
    src/lib/                 # API client, tipe, utilitas
    Dockerfile               # Target dev, build, runtime standalone
  mobile/
    app/src/main/java/id/minierp/mobile/
      core/{model,network,data,ui}/
      feature/               # Layar operasional Compose
    gradle/wrapper/          # Wrapper Gradle dengan checksum distribusi
infra/                       # Caddy HTTPS dan deployment script
.github/workflows/ci-cd.yml   # Test → build → GHCR → VPS
docs/                        # Arsitektur, API, deployment
compose.yaml                 # Development
compose.production.yaml      # Production
```

## Jalankan development

Prasyarat: Docker Engine dan Docker Compose v2.32+ (mendukung `develop.watch` dengan aksi restart). Untuk build Android: JDK 17/21 dan Android SDK 36.

```bash
cp .env.example .env
docker compose up --build --watch
```

Buka **http://localhost:3001** jika memakai `compose.override.yaml` lokal, atau **http://localhost:3000** tanpa override. Login awal: **`admin` / `SetupAdmin123!`**, berasal dari `apps/backend/seeders/admin_seeder.go`. Ganti melalui menu **Ganti password** setelah setup. Migrasi dan seed admin dijalankan otomatis. Buat ekspedisi dan barang melalui menu **Ekspedisi** dan **Barang**, lalu buat akun dan atur permission melalui **Users** dan **Roles** sebelum mencoba alur driver. Tidak ada data bisnis palsu yang dimasukkan otomatis.

- API: `http://localhost:8080`, health: `/healthz`.
- Swagger UI: `http://localhost:8080/swagger/index.html`; regenerasi dokumentasi: `make swagger`.
- PostgreSQL: `127.0.0.1:5432` (hanya development).
- Source Next.js reload otomatis; perubahan Go direstart oleh Compose watch.
- Perubahan dependency/config build: jalankan ulang `docker compose up --build --watch`.
- `docker compose down` mempertahankan database; jangan tambahkan `-v` kecuali sengaja menghapus data.
- Jika port 3000/5432/8080 terpakai, ubah port host di Compose dan `WEB_ORIGIN` agar sesuai.

Alternatif menjalankan web/API di host:

```bash
npm ci
npm run dev:frontend
# Terminal lain: export DATABASE_URL, JWT_SECRET, WEB_ORIGIN, API_PUBLIC_ORIGIN=http://localhost:8080, APP_ENV=development
cd apps/backend
go run ./cmd/api migrate
go run ./cmd/api seed
go run ./cmd/api
```

## Seeder dan RBAC

```bash
cd apps/backend
go run ./cmd/api seed                 # Semua seeder sesuai urutan registry
go run ./cmd/api seed --list
go run ./cmd/api seed PermissionSeeder # Satu seeder
```

Tambahkan fungsi seeder pada file baru di `apps/backend/seeders`, lalu daftarkan di `Registry()` dalam `database_seeder.go`. Credential admin tidak dibaca dari environment. Rerun tidak mereset password, role user, maupun permission role yang sudah diubah.

Akses efektif = gabungan permission semua role + permission langsung user. User boleh tanpa role. Tidak ada bypass berdasarkan nama `admin`; semua endpoint diperiksa berdasarkan permission. Lihat [panduan seeder dan RBAC](docs/rbac-and-seeders.md).

## Android

Base URL berupa **origin tanpa slash akhir dan tanpa `/api/v1`**. Property `apiBaseUrl` berlaku pada debug maupun release; tidak perlu mengedit source.

```bash
cd apps/mobile
# ANDROID_HOME menunjuk instalasi Android SDK
./gradlew assembleDebug -PapiBaseUrl=http://192.168.1.34:8081
./gradlew assembleRelease -PapiBaseUrl=https://domain.backend.com
```

APK debug: `app/build/outputs/apk/debug/app-debug.apk` (sudah ditandatangani debug key).
APK release: `app/build/outputs/apk/release/app-release-unsigned.apk` (perlu signing key sendiri sebelum instalasi/distribusi).

Untuk emulator Android gunakan `-PapiBaseUrl=http://10.0.2.2:8081` jika memakai override lokal. Untuk USB jalankan `adb reverse tcp:8081 tcp:8081`, lalu build debug dengan `-PapiBaseUrl=http://127.0.0.1:8081`. `localhost` pada HP bukan laptop.

Jika membangun kedua varian sekaligus, gunakan property per varian:

```bash
./gradlew assembleDebug assembleRelease \
  -PdebugApiBaseUrl=http://192.168.1.34:8081 \
  -PreleaseApiBaseUrl=https://domain.backend.com
```

Property per varian mengalahkan `apiBaseUrl`. Default debug adalah `http://10.0.2.2:8080`; default release masih URL contoh `https://logistics.example.com` dan harus diganti untuk deployment nyata. Debug mengizinkan HTTP lokal, release mensyaratkan HTTPS. Build menolak base URL yang memuat path `/api/v1`, query, atau credential. Slash yang diperlukan Retrofit ditambahkan secara internal; versi API ditentukan oleh endpoint aplikasi.

APK debug di CI tersedia sebagai artifact. QR scanner memakai Google Play services; pencarian nopol/input ID tersedia sebagai alternatif. Panduan jaringan lokal dan konfigurasi frontend: [development LAN](docs/development-lan.md).

## Alur yang tersedia

Seluruh alur dapat dijalankan melalui web. Pilih **Driver** untuk mengisi nomor kontak dan registrasi tanpa OTP; petugas menggunakan menu **Operasional** untuk proses muat, timbang, dan gate out. Android adalah pendamping lapangan dengan data dan API yang sama.

1. Driver: isi nomor HP kontak tanpa OTP → pilih ekspedisi → daftar kendaraan → QR tetap. Satpam scan → konfirmasi masuk → antrian baru.
2. Gudang: cari antrian → mulai muat → pilih barang/satuan otomatis → input qty → revisi dengan alasan → selesai muat.
3. Timbangan: scan QR → input kosong/isi → netto dihitung backend.
4. Satpam: scan QR tetap → buka kunjungan aktif → verifikasi data → indikator hijau → konfirmasi kendaraan keluar. Kunjungan berikutnya memakai QR yang sama.
5. Admin: monitoring, filter nopol/status, pagination, grafik tujuh hari, master barang/ekspedisi/akun, detail dan audit, ekspor Excel, role dinamis, direct permission user, ganti password, dan audit aktivitas sistem.

Login supir tidak memakai OTP. Nomor HP hanya menjadi kontak untuk satpam; sesi supir hanya dapat melihat kunjungan yang dibuatnya. Default `OTP_PROVIDER=disabled`. Lihat [panduan registrasi supir](docs/driver-contact.md) dan [QR tetap, gate-in, pembatalan](docs/permanent-qr-gate.md).

## Pengujian

```bash
cd apps/backend
go test ./...              # Unit tests; integration tests skip tanpa TEST_DATABASE_URL
go vet ./...
# Gunakan database test khusus, bukan database produksi
TEST_DATABASE_URL='postgres://user:password@localhost:5432/logistics_test?sslmode=disable' go test -race ./...
cd ../..
npm ci
npm run check:frontend
npm run build:frontend
cd apps/mobile
./gradlew testDebugUnitTest lintDebug assembleDebug
```

Smoke test image produksi (database sementara, terpisah dari development):

```bash
docker build -f apps/backend/Dockerfile -t mini-erp-api:local .
docker build -f apps/frontend/Dockerfile -t mini-erp-web:local .
docker compose -f infra/compose.smoke.yaml up -d --wait
address=$(docker compose -f infra/compose.smoke.yaml port web 3000)
python3 scripts/smoke.py "http://$address"
docker compose -f infra/compose.smoke.yaml down
```

Integration test memverifikasi status, revisi, duplikasi kunjungan, net weight, dua gate out bersamaan, privasi driver, RBAC, sesi kontak tanpa OTP, dan isolasi kunjungan antar sesi. Test RBAC/migrasi/seeder memakai schema terisolasi yang dibersihkan; test transaksi memakai fixture unik. Tetap gunakan database/container test khusus. Android saat ini diverifikasi melalui build dan lint; belum memiliki instrumentation test pada perangkat.

## Deployment

Dockerfile multi-stage membangun binary Go dan output standalone Next.js. PostgreSQL disimpan dalam named volume; Caddy menangani HTTPS. Android dibangun dengan Gradle, bukan dijalankan dalam container server.

Lihat [panduan deployment & CI/CD](docs/deployment.md), [kontrak API](docs/api.md), dan [keputusan arsitektur](docs/architecture.md).

## Batas versi awal

- Satu site, satu API replica, satu aplikasi Android dengan menu berdasarkan permission.
- Operasi lapangan membutuhkan jaringan; tidak ada antrean write offline.
- Token Android disimpan dalam memori ViewModel, sehingga perlu login lagi setelah proses mati. Tidak ada refresh token atau pemulihan password lupa; ganti password tersedia di web dan Android petugas.
- Master barang/ekspedisi menyediakan CRUD, pencarian, sorting, pagination, detail modal, dan halaman edit. Barang yang sudah dipakai hanya dapat dinonaktifkan, tidak dihapus. Role dan akses user dapat diubah, user dapat dinonaktifkan. Koreksi timbang pasca-finalisasi belum tersedia.
- Timbang diinput manual; integrasi serial/Bluetooth perangkat timbang belum dibuat.
- Tidak ada pembatalan kunjungan atau pembukaan kembali muatan setelah selesai; aturan tersebut perlu ditentukan sebelum ditambahkan.
- Antrian memakai sequence global, tidak reset harian. Laporan dan dashboard memakai zona Asia/Jakarta.
- Auto-deploy memerlukan repository GitHub, domain, VPS, dan secrets yang dikonfigurasi sendiri. Tidak ada server produksi yang telah dideploy oleh pembuatan project ini.

## Modul dan audit aktivitas

Mini ERP mengelompokkan model, route, handler, DTO, dan service di folder modul bisnis. Lihat [panduan modul backend](docs/backend-modules.md). Audit global mencatat request berhasil/gagal dan perubahan data sebelum/sesudah, termasuk user, role, permission, serta master data. Menu **Audit aktivitas** membutuhkan `audit.read`; lihat [cakupan dan pengoperasian audit](docs/audit-log.md).

Upgrade database existing: jalankan migrasi sampai `006_visit_stages.sql` sebelum backend baru. Untuk Docker development, `docker compose -f compose.yaml -f compose.override.yaml up -d --build` membangun image migrate terbaru dan menjalankan migrasi otomatis. Rename branding tidak memindahkan data Docker atau direktori VPS secara otomatis. Pertahankan nilai `COMPOSE_PROJECT_NAME` lama pada instalasi existing agar volume yang sama tetap digunakan; pindahkan deployment ke `/opt/mini-erp` beserta `.env` dan backup secara terencana. Namespace Android kini `id.minierp.mobile`, sehingga APK dianggap aplikasi baru. Nama database dan issuer JWT `logistics` dipertahankan untuk kompatibilitas data/sesi.

## Jika service migrate gagal saat development

Periksa `docker compose logs migrate`. Error kompilasi yang menyebut package/file sebelum refactor menandakan image development lama. `down -v` menghapus database dan cache volume, tetapi tidak membangun ulang image.

```bash
docker compose -f compose.yaml -f compose.override.yaml up -d --build
docker compose -f compose.yaml -f compose.override.yaml ps -a
docker compose -f compose.yaml -f compose.override.yaml logs --tail=100 migrate seed api
```

Compose development memakai `pull_policy: build` pada service aplikasi agar `up` biasa juga membangun source terbaru. Cache build Go dibagikan antara migrate, seed, dan API. Untuk menghentikan stack tanpa menghapus data gunakan `docker compose down` tanpa `-v`.

Nama container mengikuti `COMPOSE_PROJECT_NAME` pada `.env`, yang dapat menimpa `name: mini-erp` di Compose. Instalasi lama dapat tetap memakai nama project lama untuk mempertahankan volume database yang sama. Mengganti nilai ini membuat Compose menggunakan namespace container/volume yang berbeda; itu bukan solusi error kompilasi.

Override lokal `compose.override.yaml` menggunakan web `http://localhost:3001`, API/Swagger `http://localhost:8081`, dan PostgreSQL `127.0.0.1:65432` agar dapat berjalan bersama proyek lain pada port default. `!override` mengganti daftar port; `!reset` justru mengosongkannya. `WEB_ORIGIN` dan `API_PUBLIC_ORIGIN` di override mengikuti port host tersebut. Untuk akses LAN, atur `LAN_HOST` di `.env`, gunakan `http://LAN_HOST:3001`, dan ikuti [panduan development LAN](docs/development-lan.md). Android debug menerima `-PapiBaseUrl=http://10.0.2.2:8081` (emulator) atau IP LAN laptop (HP).

### Tampilan web

Admin panel mengadaptasi block kedua pada [shadcn/ui Blocks](https://ui.shadcn.com/blocks), yaitu `sidebar-07`, dengan sidebar yang dapat dilipat menjadi ikon dan drawer pada HP. Login menggunakan `login-03`, dengan validasi Zod/React Hook Form. Menu ditampilkan sesuai permissions pengguna, termasuk permission langsung.

Layout berada di `apps/frontend/src/features/layout/admin-shell.tsx`, login di `apps/frontend/src/features/auth/login-form.tsx`, dan komponen shadcn di `apps/frontend/src/components/ui`. Lisensi sumber disimpan di `apps/frontend/SHADCN-LICENSE.md`.

## Panduan operasional lengkap

Lihat [alur bisnis dan persiapan penggunaan](docs/business-workflow.md) untuk checklist setiap modul, urutan kerja, arti status, kondisi gagal, upgrade, dan hal yang masih membutuhkan konfigurasi produksi. Implementasi dan pemeriksaan build tidak sama dengan UAT/performance test; tes perilaku untuk perubahan terakhir ditunda sesuai permintaan.

Frontend menyediakan tema **Terang**, **Gelap**, dan **Ikuti sistem**, tersimpan di browser. Android menggunakan Material 3 dengan tema yang tersimpan di perangkat, navigasi Antrian/Daftar/Akun sesuai akses, filter/sorting, kartu kendaraan, dan formulir operasional. Ganti tema melalui ikon palet/tema di header.
