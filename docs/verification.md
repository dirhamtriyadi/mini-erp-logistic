# Hasil verifikasi lokal — 19 Desember 2026

| Pemeriksaan                                                   | Hasil                                                                                                                                                                                                                                                                                                                                      |
| ------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Go unit + PostgreSQL integration tests, `go test -race ./...` | Lulus pada database test terpisah, termasuk migrasi 003 RBAC/004 soft delete/005 activity log, upgrade akun lama, permission langsung, multi-role, pencabutan akses pada token aktif, seeder idempotent, serta regression test REST                                                                                                        |
| Kontrak REST                                                  | Lulus: envelope + request ID, 201/Location, 204 kosong, detail/PATCH/DELETE, FK conflict, validasi JSON/content type/ukuran body, pagination/filter/sorting stabil, soft delete                                                                                                                                                            |
| Swagger                                                       | Seluruh 50 operasi cocok dengan route Gin; UI/JSON dapat diakses; regenerasi menghasilkan file identik; tersedia di image runtime                                                                                                                                                                                                          |
| Audit sistem PostgreSQL                                       | Lulus: before/after, atribusi dan korelasi request, login gagal/logout/panic, rollback, penolakan UPDATE/DELETE/TRUNCATE histori, fail-closed saat store tidak tersedia, serta 10 request paralel pada pool 2 koneksi                                                                                                                      |
| Refactor modul                                                | Model/route/handler/service satu folder per modul; seluruh tes sebelumnya tetap lulus                                                                                                                                                                                                                                                      |
| `go vet ./...`                                                | Lulus                                                                                                                                                                                                                                                                                                                                      |
| Next.js TypeScript + ESLint                                   | Lulus                                                                                                                                                                                                                                                                                                                                      |
| Next.js production build                                      | Lulus, termasuk build di Docker                                                                                                                                                                                                                                                                                                            |
| Dockerfile API dan web, target runtime                        | Berhasil dibangun dan dijalankan                                                                                                                                                                                                                                                                                                           |
| Smoke test melalui Next.js proxy → API → PostgreSQL           | Lulus: envelope/status/header melalui proxy, pagination/sorting, detail muatan/timbang, alur operasional penuh, role dinamis, user tanpa role dengan permission langsung, PUT/DELETE melalui proxy frontend, pencabutan permission, ganti password, audit perubahan qty sebelum/sesudah, filter/detail audit, serta 403 audit untuk driver |
| Compose development dan production config                     | Valid                                                                                                                                                                                                                                                                                                                                      |
| Shell syntax deployment script                                | Valid                                                                                                                                                                                                                                                                                                                                      |
| Android `assembleDebug`, `assembleRelease`                    | Berhasil; release APK belum ditandatangani                                                                                                                                                                                                                                                                                                 |
| Android `lintDebug`                                           | 0 error, 13 warning: pembaruan dependency, aturan backup/icon aplikasi, dan saran Kotlin extension                                                                                                                                                                                                                                         |
| Android unit-test task                                        | Tidak ada source unit test Android; bukan bukti pengujian perilaku perangkat                                                                                                                                                                                                                                                               |

APK debug: `apps/mobile/app/build/outputs/apk/debug/app-debug.apk`.
APK release unsigned: `apps/mobile/app/build/outputs/apk/release/app-release-unsigned.apk`.
Laporan Android lint lokal: `apps/mobile/app/build/reports/lint-results-debug.html` (diabaikan Git).

Belum dilakukan: pengujian kamera/QR pada perangkat fisik, browser E2E dengan backend nyata melalui interaksi UI, pengiriman SMS/WhatsApp nyata, penandatanganan/distribusi Android, eksekusi workflow di GitHub, deployment SSH/HTTPS ke VPS, serta latihan restore database produksi. Smoke test memverifikasi endpoint melalui image produksi, bukan otomasi klik UI.

Perubahan struktur memakai `apps/backend`, `apps/frontend`, `backend/cmd/api`, root `backend/migrations`, dan `backend/seeders`. Tidak ada referensi credential seeder di konfigurasi environment.

Container dan database sementara pengujian dibersihkan. Nama image build berikutnya adalah `mini-erp-api:local` dan `mini-erp-web:local`; rename source tidak mengganti tag image lokal yang sudah ada. Repository Git lokal diinisialisasi pada branch `main`; belum ada commit atau remote GitHub.

Kontrak REST terbaru didokumentasikan di `docs/api.md`. Client Next.js dan Kotlin sudah membaca envelope `data`/`meta`; default page size 50 dan maksimal 100. CI memeriksa dokumentasi Swagger yang belum diregenerasi.

Branding: Mini ERP pada web, Android (`id.minierp.mobile`), Compose, Docker image, workflow, Swagger, dan dokumentasi. Modul Go menjadi `mini-erp/backend`. Volume/database development existing tidak dimigrasikan atau dihapus oleh perubahan nama. Lihat README untuk mempertahankan `COMPOSE_PROJECT_NAME` instalasi lama.

Verifikasi rename ke Mini ERP: `go test ./...` (tes PostgreSQL dilewati tanpa TEST_DATABASE_URL), TypeScript/ESLint frontend, dan Android `assembleDebug` lulus. Image Docker dan APK release belum dibangun ulang khusus rename ini; hasil integrasi/audit pada tabel di atas berasal dari verifikasi implementasi sebelumnya.

Perbaikan startup development: image lama telah dibangun ulang; migrate dan seed selesai dengan exit 0. Stack Mini ERP dibiarkan berjalan pada web 3001, API 8081, dan PostgreSQL 65432 agar tidak berbenturan dengan proyek bengkel. HTTP web/health/Swagger 200 dan proxy `/api/v1/me` tanpa sesi 401 sudah diverifikasi. Compose development memakai `pull_policy: build` dan cache Go bersama.

Pembaruan UI shadcn: admin shell mengadaptasi `sidebar-07` dan login `login-03`. TypeScript, ESLint, dan build produksi lulus. Chromium desktop 1440px dan mobile 390px memverifikasi validasi login, error API, tampil/sembunyikan password, login/logout, sidebar lipat/drawer, navigasi master/user/audit, menu berbasis permission, tidak ada overflow horizontal halaman, serta tidak ada runtime exception. Tes interaksi memakai API fixture di browser, bukan menulis data ke database aplikasi. Screenshot login/dashboard desktop/mobile diperiksa secara visual.

Container development web dibangun ulang dengan dependency shadcn. Cache `.next/dev` lama dipindahkan ke backup di volume `.next` karena menyimpan kegagalan resolusi dependency CSS; setelah restart frontend, pengujian browser lulus. Stack database/API tetap berjalan.

Riwayat sebelum katalog permission dibuat read-only: menu Users, Roles, dan Permissions masing-masing memiliki daftar, detail, tambah, edit, dan hapus. Chromium dengan API fixture lulus untuk ketiga alur CRUD, penetapan role dan permission langsung, perubahan status user, pencarian, sorting, pagination, retry daftar gagal, pembatalan hapus, konflik 409, navigasi mobile, serta penyembunyian menu tanpa access.manage. Screenshot desktop/mobile diperiksa. Verifikasi API development nyata melalui proxy dengan Origin sesuai WEB_ORIGIN berhasil: login 200, daftar users/roles/permissions 200 (masing-masing total 1/5/17 saat diuji), logout 204. Tidak ada perubahan CRUD pada database development; interaksi CRUD memakai fixture.

Katalog permission kini dikelola kode/seeder/migrasi dan hanya dapat dibaca melalui API. Menu Permissions dan endpoint POST/PATCH/DELETE permission dihapus; Users dan Roles tetap mendukung pemberian/pencabutan permission yang tersedia. Swagger diregenerasi. `go test -race ./...` lulus dengan PostgreSQL sementara, termasuk regression test seluruh metode tulis katalog menghasilkan 405 dan tidak mengubah data, serta tes RBAC/direct permission/seeder. TypeScript, ESLint, dan build frontend lulus. Browser dengan fixture memastikan menu Permissions tidak ada di desktop/mobile dan penyimpanan akses role/user tetap berjalan. API development direstart untuk memuat route terbaru; PostgreSQL tes sudah dibersihkan.

Pembaruan aksi tabel: TypeScript, ESLint, dan build produksi frontend lulus. Chromium dengan API fixture memverifikasi menu titik tiga, numbering 1–10 lalu 11 pada halaman berikutnya, modal detail yang dapat ditutup dengan Escape, pembatalan/konflik/sukses penghapusan, URL tambah/edit Users dan Roles, refresh halaman edit, login dari deep link, kembali ke daftar setelah simpan, data tidak ditemukan, serta penolakan UI tanpa akses. Tabel antrian dan audit menggunakan pola aksi/detail/numbering yang sama. Tampilan desktop dan mobile diperiksa; tidak ada perubahan data operasional selama tes ini.

Development LAN/base URL: frontend, health API, dan Swagger 200 dari host melalui IP LAN. Reproduksi aset Next.js dengan Origin LAN sebelumnya 403; setelah allowedDevOrigins mengikuti WEB_ORIGIN menjadi 200, origin asing tetap 403. Proxy anonymous `/me` tetap 401 sesuai kontrak. Android debug/release dan lintDebug berhasil; testDebugUnitTest tidak memiliki source test. BuildConfig menyimpan origin tanpa slash, debug ke `http://192.168.1.34:8081`, release unsigned ke URL contoh `https://domain.backend.com` (bukan deployment backend nyata). Property apiBaseUrl diuji dengan assembleDebug; URL ber-path `/api/v1` serta URL HTTP untuk release ditolak. Validasi origin frontend juga diuji. TypeScript/ESLint/build frontend lulus.

Kendala koneksi HP teridentifikasi dari rute ke `192.168.1.7` yang masuk Tailscale table 52. Policy routing khusus `192.168.1.0/24` pada profil Wi-Fi diperbarui; rute kini wlan0 dan ping HP berhasil, sedangkan `192.168.10.1` tetap melalui Tailscale. Aturan tersimpan di profil NetworkManager, rollback dicatat di development-lan.md. Pengguna mengonfirmasi frontend dan backend /healthz sudah bisa dibuka langsung dari Android setelah perbaikan.

Perbaikan aksi localhost: request-security middleware kini mendukung WEB_ALLOWED_ORIGINS sebagai allowlist tambahan eksplisit di samping WEB_ORIGIN/API_PUBLIC_ORIGIN. Override development mengizinkan localhost:3001 dan 127.0.0.1:3001 selain IP LAN. `go test -race ./...` dengan PostgreSQL sementara lulus: sesi cookie login/POST/PATCH/PUT/DELETE/logout dari ketiga origin bekerja; origin asing/missing origin dan user tanpa permission tetap ditolak. Production tidak otomatis menerima origin lokal. Browser nyata melalui Next.js pada localhost dan IP LAN memverifikasi login berhasil, POST body kosong mencapai validator (422, tanpa perubahan user), dan logout 204. API development telah direcreate dengan environment baru; database tes sudah dibersihkan.

## Penyelesaian alur bisnis V1 dan tema (19 Desember 2026)

Kebutuhan operasional dipetakan dalam [business-workflow.md](business-workflow.md). Ditambahkan tujuh tahap dengan audit atomik (registered → queued dan weighed → waiting_exit otomatis), migrasi 006 untuk data lama, Excel empat sheet dengan snapshot repeatable-read, CRUD UI Barang/Ekspedisi, pagination/sorting monitoring, serta timeline/revisi yang dapat dibaca pada modal detail. Android mendapat filter/sorting, refresh foreground 10 detik, invalidasi cache manual, normalisasi HP, ganti password petugas, penanganan sesi kedaluwarsa, dan logout melalui endpoint backend.

Frontend memiliki next-themes dengan Terang/Gelap/Ikuti sistem pada login/admin; Android memakai Material 3 dan preferensi tema tersimpan. Bukti build akhir: `go build ./...` dan `go vet ./...` lulus; TypeScript/ESLint dan Next.js production build lulus; Gradle `assembleDebug assembleRelease lintDebug` lulus, tanpa error lint (14 warning, 2 hint). Debug memakai `http://192.168.1.34:8081`; release unsigned memakai URL contoh `https://domain.backend.com`, belum ditandatangani/distribusikan.

Sesuai permintaan pengguna, **tidak menjalankan emulator atau tes perilaku untuk perubahan alur ini**. Kasus regresi tujuh tahap dan workbook disiapkan namun belum dieksekusi; hasil tes lama di atas tidak membuktikan perilaku kode terbaru. Verifikasi build/static analysis tidak menggantikan UAT lapangan, QR kamera, pengiriman OTP nyata, atau load test.

Compose development dibangun ulang; migrate/seed selesai dan database melaporkan `006_visit_stages.sql`. API direstart untuk memuat source terbaru. Tidak ada penghapusan volume/database atau pemasukan data bisnis palsu. Adapter OTP, HTTPS/domain produksi, signing Android dan secrets CI/CD tetap perlu dikonfigurasi pemilik deployment; tidak ada deployment VPS yang dilakukan pada perubahan ini.

## Seluruh alur operasional pada web

Frontend ditambah login driver OTP, registrasi kendaraan, QR SVG yang bisa diunduh, scanner kamera/gambar/ID, halaman `/admin/operations/{uuid}`, dan menu proses kendaraan pada tabel. Halaman ini menjalankan mulai muat, tambah/revisi qty, selesai muat dengan konfirmasi, penimbangan dengan preview netto, pemeriksaan gate, serta konfirmasi kendaraan keluar. Semua mutasi memakai endpoint Gin yang sama dengan Android; permission dan state machine tetap ditegakkan backend. Akses registrasi tetap membutuhkan login HP terverifikasi, bukan bypass role admin. Barang di-cache per user selama 5 menit dengan tombol pembaruan; cache dibersihkan pada login/logout/sesi kedaluwarsa.

TypeScript, ESLint dan Next.js production build akhir lulus. Container web development dibangun ulang untuk dependency `qrcode.react` dan `html5-qrcode`; backend/database tidak diubah pada tahap ini. Pengujian interaksi browser, kamera, pengiriman OTP, dan UAT lintas web/Android **belum dijalankan**, mengikuti penundaan tes oleh pengguna. Tidak menjalankan emulator. Panduan langkah per peran tersedia di business-workflow.md.

## Integrasi Whatsmeow OTP (19 Desember 2026)

Provider Whatsmeow berada dalam proses backend Go dengan session store PostgreSQL, pairing QR, reconnect, logout perangkat, permission `whatsapp.manage`, endpoint Gin/Swagger, dan halaman admin WhatsApp OTP. Provider diinjeksikan ke modul identity; pembuatan/verifikasi OTP tetap di backend. Mode whatsmeow tidak mengembalikan dev_code; gagal mengirim membatalkan challenge yang sesuai. Mode console tetap tersedia secara eksplisit untuk development/test dan dilarang pada production. Smoke stack memakai console.

`go build ./...`, `go vet ./...`, build binary tanpa CGO, TypeScript/ESLint dan Next.js production build berhasil. Dokumentasi Swagger diregenerasi. Kasus regresi delivery failure/offline/cooldown/one-time/no-code-exposure serta expiry QR disiapkan, tetapi tidak dijalankan sesuai penundaan tes oleh pengguna. Tidak menjalankan emulator.

Stack development dibangun ulang. Migrasi aplikasi terakhir `007_whatsapp_permission.sql`; schema session Whatsmeow terbentuk, permission terpasang. Pembacaan metadata setelah restart menunjukkan nol device tersimpan: belum ada pairing atau pengiriman WhatsApp nyata oleh agen. User perlu memasangkan nomor sendiri melalui `/admin/whatsapp`. Hasil build/startup ini bukan bukti keberhasilan pengiriman nyata, penerimaan pesan, reconnect perangkat, atau UAT browser. Panduan operasional dan batas dukungan ada di whatsapp-otp.md.

## Grafik dashboard berdasarkan referensi video — 19 Desember 2026

Ditambahkan distribusi status kunjungan terdaftar hari ini dan netto per ekspedisi berdasarkan waktu penimbangan hari ini (WIB), dengan snapshot read-only repeatable-read, Swagger, tampilan responsif terang/gelap, serta empty state. Tidak memerlukan migrasi atau dependency baru.

Verifikasi: `go build ./...`, `go vet ./...`, TypeScript, ESLint, dan build production Next.js lulus. Swagger berhasil diperbarui. Backend development dimuat ulang. Unit/integration test, pengujian interaksi browser, alur operasional nyata, dan emulator tidak dijalankan sesuai arahan menunda pengujian.

## Sampah, reset password dan form akses — 19 Desember 2026

- User/role/barang/ekspedisi memakai soft delete; Sampah menyediakan restore individual/terpilih/semua dan purge individual/terpilih dengan permission, transaksi atomik, serta referensi histori tetap utuh.
- Reset password pada menu aksi Users memerlukan access.manage + users.reset_password, bcrypt, minimum 8 karakter, dan mencabut sesi lama.
- Form user/role memakai combobox pencarian multi-select, mengambil seluruh halaman role/permission, serta tata letak panel responsif.
- `go build ./...` dan `go vet ./...` lulus. Pengujian `internal/httpapi/trash_reset_test.go` disiapkan; paket pengujian HTTP API berhasil dikompilasi dengan `go test -c` tanpa mengeksekusi test. Ekspektasi delete ekspedisi pada pengujian lama diperbarui menjadi soft delete.
- TypeScript, ESLint, dan build production frontend lulus. Swagger diperbarui. Migrasi 008 berhasil diterapkan ke development; backend dimuat ulang.
- Pengujian perilaku endpoint, interaksi browser, dan emulator tidak dijalankan; tidak ada data bisnis dihapus/dipulihkan maupun password pengguna direset selama pengerjaan.

## IP audit dan menu Master Data — 19 Desember 2026

Sidebar mengelompokkan Barang/Ekspedisi sebagai submenu Master Data, dengan parent landing page dan breadcrumb. Submenu mengikuti permission masing-masing.

Gateway Caddy development mempertahankan port web 3001 dan API 8081 pada override LAN. Caddy mengirim IP peer, backend mempercayai IP edge tertentu pada jaringan terpisah; tidak meneruskan klaim IP arbitrer dari browser. Konfigurasi production mengikuti pola yang sama. Log lama tidak diubah.

`go build`, `go vet`, kompilasi paket pengujian HTTP API tanpa eksekusi, TypeScript, ESLint, dan build frontend lulus. Konfigurasi Compose serta Caddy development valid. Pengujian batas IP tepercaya disiapkan di `proxies_test.go`; pengujian perilaku browser/perangkat/emulator tetap ditunda.

Konfigurasi Caddy production juga valid. Gateway development sudah aktif; backend healthy. Pemeriksaan ketersediaan web `127.0.0.1:3001/`, API `127.0.0.1:8081/healthz`, dan API melalui gateway web `127.0.0.1:3001/healthz` semuanya HTTP 200. IP gateway dan backend ditetapkan terpisah agar tidak bentrok saat alokasi jaringan Docker. IP dari Android/LAN belum diuji pada perangkat.

## Perbaikan kegagalan CI — 20 Desember 2026

Setup Android sekarang menetapkan paket `platform-tools platforms;android-36 build-tools;36.0.0` secara eksplisit; tidak memakai default action yang mencoba memasang paket lama `tools`.

Kegagalan backend direproduksi pada PostgreSQL 17 sementara: `TestTrashLifecyclePostgres` salah memetakan JSON `has_next` ke struct test tanpa tag JSON. Test sekarang memakai `httpx.Pagination`, memeriksa error decode, dan mencetak metadata bila assertion gagal. Kontrak API tidak berubah.

Seluruh `go test -race ./...` lulus setelah perbaikan, termasuk HTTP API. Database development tidak digunakan untuk pengujian, dan container PostgreSQL sementara telah dihentikan/dihapus otomatis. Task Android `testDebugUnitTest lintDebug assembleDebug` selesai sukses; unit-test Android berstatus NO-SOURCE karena belum ada file unit test. Tidak ada emulator yang dijalankan. Keberhasilan lokal belum menggantikan hasil workflow GitHub yang dijalankan ulang setelah push.

## Mode production di belakang Nginx host — 20 Desember 2026

Ditambahkan compose.nginx.yaml, Caddyfile.nginx, dan virtual host bootstrap logistics.nginx.conf. Caddy hanya dipublikasikan pada 127.0.0.1:8088; Nginx host menangani domain/TLS. Script deploy memilih overlay melalui DEPLOY_PROXY=nginx di .env server, termasuk rollback, dan workflow menyalin konfigurasi baru. Audit memakai alamat klien dari gateway Nginx yang ditetapkan secara eksplisit.

Validasi yang dijalankan: konfigurasi Caddy valid; nginx -t di container sementara lulus; hasil merge Compose dipastikan hanya memiliki satu published port Caddy pada loopback 8088 dan memilih file konfigurasi yang benar; bash -n script deploy/workflow dan git diff --check lulus. Tidak ada perubahan atau restart Nginx di VPS, penerbitan sertifikat, atau pengujian browser/Android pada server pengguna. Aktivasi VPS memerlukan langkah di deployment-nginx.md.

## Audit noise and visible-page polling (2026-12-20)

- Backend `go test -race ./...` passed with PostgreSQL 17 in an isolated temporary container/schema; production data was not used. New coverage verifies successful routine reads add zero audit rows, exports retain correlated start/result events, failed reads remain logged, and both audit scopes preserve immutable legacy history. Existing mutation, denial, credential redaction, transaction rollback, and concurrency tests passed.
- `go vet ./...`, Swagger generation, frontend TypeScript/ESLint, and Next.js production build passed.
- Headless Chromium with API fixtures verified default important/all scope selection, no dashboard/queue calls on the audit page, dashboard/queue-specific polling, cached principal refresh, no polling requests while hidden, and immediate refresh when visible. No Android emulator was run.
- Merged production + Nginx Compose configuration validated using dummy settings. API technical log rotation is 3 × 10 MB with Docker local logging; database audit history is not deleted. No new migration or environment variable is required.

## Driver contact entry without OTP (2026-12-20)

- Backend race tests passed against an isolated PostgreSQL 17 database. Contact-session regression covers normalized phone storage, no existing-account takeover, separate ownership for identical phone numbers, denied staff operations, no OTP challenges, audit attribution, logout revocation, expiry, and live permission changes with a guest capability ceiling.
- Go vet, frontend TypeScript/ESLint, production build, Swagger regeneration passed. Chromium fixture flow verified contact input → registration → QR and clickable phone, without any OTP request.
- Android lintDebug, assembleDebug and assembleRelease passed. No emulator/device was launched. Release origin is https://logistics.triyadi.dev; the new release APK is unsigned and must be signed manually with the existing keystore before installation.
- Migration 009 is additive; existing credentials and visits remain intact. New sessions do not create user accounts or treat phone numbers as verified ownership.

## Permanent vehicle QR and cancellation (2026-12-20)

- Backend race suite passed with isolated PostgreSQL 17. Coverage includes concurrent gate-in (eight requests, one visit), stale entry retries after exit, QR reuse, snapshot preservation, public-session ownership and staff capability ceiling, cancellation freezing normal operations, complete load returns, permission/policy checks for weighing waivers, and concurrent cancelled gate-out.
- Upgrade tests verify legacy profile/snapshot backfill, stable QR on rerun, and no fabricated historical gate-entry. Excel tests preserve original qty and separately show returned/shipped qty plus cancellation metadata.
- End-to-end HTTP smoke through the local Next proxy passed for normal loading/revision/weighing/exit and a subsequent cancelled visit using the same QR. All fixtures were in a temporary database, not production.
- Headless Chromium with the real temporary backend passed registration → vehicle QR → confirmed gate-in → cancellation request → empty confirmation → approval → empty weighing → gate-out, registry search and action menu, and a 390 px viewport without overflow or JavaScript errors. Camera hardware and Android device UAT were not run.
- TypeScript, ESLint, production Next build, Android lintDebug / assembleDebug / assembleRelease passed. APK version 0.2.0 uses production origin for release and remains unsigned; sign using the existing keystore. No emulator was launched.

## Guard-owned cancellation (2026-12-20)

Migration 011 and fresh seed defaults give cancellation request, empty confirmation, approval, and policy-controlled waiver to the security role. Admin and warehouse default roles cannot cancel; custom/direct grants remain configurable. Regression coverage checks denied admin/warehouse requests, guard attribution, and continued authorization after renaming the guard role. Weighing remains a separate permission and the default empty-weighing requirement is unchanged.

## Readable license plates (2026-12-20)

Web, Android, and Excel display standard plates as `AA-1234-BCD`. Vehicle identity remains canonical so existing QR codes and uniqueness are preserved. PostgreSQL race tests passed for separator-tolerant registration/search, duplicate rejection, and report output. Chromium fixture verification passed spaced input formatting on blur, canonical submit, registry/detail/action labels, and a narrow viewport. Frontend TypeScript/ESLint/build and Android lintDebug/assembleDebug/assembleRelease passed; APK version 0.2.1 (versionCode 3), no emulator.

## Direct guard cancellation (2026-12-20)

- One atomic guard decision records reason, physical-empty confirmation, complete load returns, cancellation actor/time, and `cancelled_waiting_exit`. No approval is required or created. Old separate confirmation/approval endpoints return 410. Physical gate-out and the configured empty-weighing policy remain separate.
- PostgreSQL race suite passed for authorization, rejected partial returns without state changes, final cancellation without approval, duplicate rejection, legacy pending requests (with and without existing returns), and concurrent exit. Migration 012 tests preserve historical approved decisions and leave undecided legacy requests pending. Excel includes final cancellation actor/time/ID.
- Frontend TypeScript/ESLint/build, Go vet, and formatting passed. Headless Chromium API-fixture check verified mandatory physical confirmation, exactly one cancellation request, final status, no approval button, retained weighing requirement, and a 390 px viewport without overflow or JavaScript errors.
- Android lintDebug/assembleDebug/assembleRelease passed without emulator or device tests. APK 0.2.2 (versionCode 4), release origin https://logistics.triyadi.dev, remains unsigned for manual signing with the existing keystore.

## Cancelled empty vehicles may exit immediately (2026-12-20)

- Removed weighing/waiver as a cancelled gate-out prerequisite. A final guard cancellation plus physical-empty confirmation allows exit immediately, including existing cancellation records; normal loaded exits still require normal weighing. Old CANCEL_REQUIRE_WEIGHING settings no longer block cancellation exits. Historical weights, waivers, returns, and decisions remain unchanged.
- PostgreSQL race suite passed for cancellation with returned loads and with no loads, direct permission grants without waiver permission, stale environment settings, legacy pending records, duplicate/concurrent exits, and unchanged normal workflow. Smoke now exits a cancelled empty vehicle without a weighing request.
- Browser fixture verification passed immediate and reloaded IZIN KELUAR with the exit button enabled and no weight/waiver, mandatory physical-empty confirmation, and a narrow viewport. TypeScript/ESLint/build, Go vet, formatting, Android lintDebug/assembleDebug/assembleRelease passed. No emulator or real-device test. Unsigned release APK 0.2.3 (versionCode 5) uses the production origin.

## Vehicle and operational management (2026-12-20)

- Added independent update/delete/restore/purge permissions, seeded and migrated for admin. Identity corrections require a reason, preserve permanent QR and historical snapshots, and revoke phone-session linkage when contact identity changes. Soft-deleted visits are excluded from normal reads, writes, dashboard, and exports.
- PostgreSQL race suite and targeted management regressions passed: direct grants and live permission changes, denied actions, snapshot isolation, active-vehicle deletion conflict, deleted-record 404s, restore-all rollback on competing active visits, parent-first restore, batch purge, and retained immutable evidence with new-history parent validation.
- Real PostgreSQL/API/Next proxy browser flow passed vehicle and visit edits, telephone/plate changes, an expedition beyond the first 100 results, separate edit pages, soft delete, selected restore/purge, and restore-all. Production smoke script now covers the management lifecycle. Temporary fixtures only; no production business records were changed by these tests.
- Frontend TypeScript/ESLint/build, Go vet, Swagger generation, and formatting passed. Android lintDebug/assembleDebug/assembleRelease passed after retrying an incremental APK packaging failure. No emulator or device was launched; the release APK is unsigned for manual signing.

## Unit weights and net-weight comparison (2026-12-20)

- Decimal comparison tests cover over/under/equal, fractional quantities, rounding the sum once, no loads, missing reference weights, and cancellation exclusion. PostgreSQL tests verify input bounds/precision, load snapshots surviving master edits, qty revisions preserving reference weights, informative discrepancies without new exit blocking, unit changes clearing stale master references, and unknown historical weights remaining unknown.
- Excel tests verify expected weight, signed difference, readable comparison status, per-load reference weight, and blank values for incomplete references. Real API/browser verification passed comma-decimal master entry, master list display, live weighing preview, over/under results, historical snapshot isolation, incomplete-reference warning, a 390 px viewport, and no JavaScript errors.
- Frontend TypeScript/ESLint/build, Go vet, Swagger generation, and Android lintDebug/assembleDebug/assembleRelease passed. No emulator or physical device test. Component release versions are documented in weight-comparison.md; release APK remains unsigned.

### Koreksi konsistensi rilis 0.3.0

Audit remote tags dan GitHub Releases menemukan rilis terakhir v0.2.3, ketidaksesuaian tag v0.2.0/Android 0.1.0 serta v0.2.1/Android 0.2.2. Nomor lokal 0.4.0 bukan rilis terpublikasi. Metadata kini mengikuti VERSION 0.3.0, Android versionCode 8; riwayat tag lama dipertahankan. Checker versi lulus untuk tag v0.3.0, menolak tag berbeda, metadata komponen yang menyimpang, serta catatan rilis yang hilang. Swagger digenerate ulang. Tidak ada emulator yang dijalankan.
