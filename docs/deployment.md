# Docker dan GitHub Actions

## Topologi produksi

Satu VPS Linux x86_64 dengan Docker Engine + Compose, domain mengarah ke IP VPS, port 80/443 terbuka. Backend dan database tidak diekspos ke publik; Caddy meneruskan `/api/*`, `/swagger/*`, dan `/healthz` ke API, sisanya ke Next.js. Server tidak membangun source; image sudah dibangun CI.

CPU 2 core/RAM 4 GB adalah titik awal untuk beban kecil, bukan kapasitas terjamin. Pantau latensi, koneksi DB, disk backup, dan memori. Build dilakukan di runner CI agar VPS tidak terbebani.

Jika port 80/443 sudah dipakai Nginx host, gunakan [panduan deployment di belakang Nginx](deployment-nginx.md) dan overlay `compose.nginx.yaml`. Jangan menghentikan layanan website lain.

## Setup awal VPS

1. Buat user deployment dengan akses Docker dan direktori `/opt/mini-erp` yang dimilikinya. Akses Docker setara kemampuan administratif di host; gunakan akun khusus.
2. Salin `.env.production.example` menjadi `/opt/mini-erp/.env`, `compose.production.yaml` ke `/opt/mini-erp`, dan `infra/{Caddyfile,deploy.sh}` ke `/opt/mini-erp/infra`.
3. Isi database credentials, `JWT_SECRET` acak minimal 32 byte, `DOMAIN`, `WEB_ORIGIN` HTTPS, dan referensi image. Gunakan password DB alfanumerik acak agar tidak memerlukan URL encoding DSN. Atur file `.env` mode 600.
4. Untuk image GHCR privat, jalankan `docker login ghcr.io` di VPS dengan token read:packages menggunakan `--password-stdin`. Jangan memakai token tulis milik CI sebagai credential runtime.
5. Tambahkan DNS domain dan pastikan HTTPS dapat diterbitkan Caddy.

Bootstrap setelah image tersedia:

```bash
cd /opt/mini-erp
docker compose --env-file .env -f compose.production.yaml pull
docker compose --env-file .env -f compose.production.yaml up -d --wait db
docker compose --env-file .env -f compose.production.yaml run --rm migrate
docker compose --env-file .env -f compose.production.yaml run --rm seed
docker compose --env-file .env -f compose.production.yaml up -d --wait api web caddy
```

Seed membuat akun awal `admin` / `SetupAdmin123!` dari `apps/backend/seeders/admin_seeder.go`, tanpa credential login di `.env`. Ganti password melalui menu **Ganti password**. Rerun tidak mereset password maupun akses akun yang sudah ada.

## GitHub

Push monorepo ke repository GitHub dengan branch `main`. Workflow `.github/workflows/ci-cd.yml` menjalankan:

1. Go formatting, vet, test dengan race detector dan PostgreSQL nyata.
2. npm ci, TypeScript, ESLint, build Next.js.
3. Gradle Android lint, unit-test task, build debug APK, upload artifact.
4. Jika semua lulus pada `main`: build image, smoke test alur lengkap menggunakan container sementara, lalu push `ghcr.io/owner/repo-api:SHA` dan `ghcr.io/owner/repo-web:SHA`.
5. Jika variable `DEPLOY_ENABLED=true`: deploy ke environment `production` melalui SSH.

Buat environment GitHub **production**, lalu isi bagian **Environment secrets** (bukan Environment variables):

| Secret               | Isi                                                                   |
| -------------------- | --------------------------------------------------------------------- |
| `DEPLOY_HOST`        | hostname/IP VPS, tanpa prefix SSH                                     |
| `DEPLOY_USER`        | user deployment                                                       |
| `DEPLOY_SSH_KEY`     | private key khusus deployment                                         |
| `DEPLOY_KNOWN_HOSTS` | host key SSH yang fingerprint-nya telah diverifikasi di luar workflow |

Nama secret harus persis sesuai tabel. Workflow membaca `secrets.*`; nilai yang hanya berada di Variables tidak terbaca sebagai secret. Preflight menghentikan deployment sebelum SSH dan menyebut nama secret kosong tanpa menampilkan nilainya. Jika SSH hanya menampilkan `usage: ssh`, periksa terutama `DEPLOY_HOST` dan `DEPLOY_USER`.

Tambahkan repository variable `DEPLOY_ENABLED=true` setelah bootstrap. Atur variable `DEPLOY_PORT` pada environment `production` untuk port SSH khusus, misalnya `1122`. Jika kosong, port default adalah `22`. Port divalidasi dalam rentang 1–65535 dan diterapkan pada seluruh perintah ssh/scp. Tidak menggunakan `StrictHostKeyChecking=no`. `GITHUB_TOKEN` bawaan dipakai untuk publish GHCR; workflow memiliki packages:write hanya pada job images.

Untuk port `1122`, isi `DEPLOY_HOST` tetap berupa IP/domain tanpa port. Format `DEPLOY_KNOWN_HOSTS` harus memakai `[host]:port`, misalnya:

```text
[vps.example.com]:1122 ssh-ed25519 PUBLIC_HOST_KEY_ASLI
```

Ambil public host key melalui console VPS tepercaya menggunakan `cat /etc/ssh/ssh_host_ed25519_key.pub`, lalu tambahkan `[host]:1122` di depannya. Host harus sama dengan `DEPLOY_HOST`. Jangan memakai private host key atau hanya fingerprint sebagai isi known_hosts.

Auto-deploy tidak membutuhkan Jenkins. Proteksi branch dan required checks dapat diaktifkan di GitHub. Jika environment diberi required reviewer, deployment akan menunggu review sesuai pengaturan GitHub.

## Deploy, backup, rollback

`infra/deploy.sh` mengunci deployment memakai `flock`, pull image commit yang baru, mengambil `pg_dump -Fc`, menjalankan migrasi, dan menunggu healthcheck API/web. `.env` diperbarui ke image baru hanya setelah deployment sehat.

Jika healthcheck aplikasi gagal, script mencoba mengembalikan image aplikasi dari `.env` sebelumnya. Migrasi database tidak dibalik otomatis. Gunakan pola expand/contract untuk migrasi berikutnya. Backup bukan jaminan tanpa kehilangan data jika ada write setelah backup; hentikan write sebelum restore terencana. Deployment satu instance dapat mengalami downtime singkat.

Backup tersimpan di `/opt/mini-erp/backups` (direktori 700, file 600). Atur backup terjadwal terpisah, retensi, dan salinan off-host; script ini hanya backup pra-deploy, belum menyediakan retensi otomatis.

Contoh backup manual:

```bash
cd /opt/mini-erp
umask 077
mkdir -p backups
docker compose --env-file .env -f compose.production.yaml exec -T db   sh -c 'pg_dump -U "$POSTGRES_USER" -d "$POSTGRES_DB" -Fc' > backups/manual.dump
```

Uji restore ke database **terpisah** sebelum mengandalkan backup. Buat database tujuan kosong dan gunakan `pg_restore --no-owner -d DATABASE_TUJUAN`; jangan menjalankan restore destruktif terhadap produksi tanpa rencana downtime dan backup terbaru.

## Registrasi supir dan WhatsApp opsional

Supir mengisi nomor HP kontak tanpa OTP. Default `OTP_PROVIDER=disabled`; tidak perlu pairing atau layanan pengiriman. Migration 009 berjalan otomatis saat deployment. Integrasi Whatsmeow dapat tetap diaktifkan secara opsional melalui `OTP_PROVIDER=whatsmeow`, tetapi endpoint login OTP tetap nonaktif. Lihat [panduan kontak supir](driver-contact.md).

Command migrate memperbarui schema aplikasi dan tabel sesi milik versi Whatsmeow yang dikunci di go.mod. API hanya membuka store existing; migrasi library tidak dilakukan saat startup HTTP. Satu proses API memegang advisory lock PostgreSQL untuk sesi WhatsApp. Jangan menjalankan dua replica API Whatsmeow terhadap database yang sama. Deploy satu instance ini mengalami jeda reconnect; lihat [panduan WhatsApp](whatsapp-otp.md).

Backup PostgreSQL mencakup material sesi WhatsApp. Batasi akses backup/database. Jangan memasang trigger snapshot audit umum pada tabel `whatsmeow_*`: tabel itu mengandung material sesi, bukan data bisnis. Event status koneksi dan penerimaan pengiriman dicatat tanpa isi OTP/QR/kunci sesi.

Mode `console` hanya untuk development/test dan menghasilkan `dev_code`; production menolak startup mode tersebut. Smoke stack CI secara eksplisit menggunakan console agar tidak mengirim pesan WhatsApp. Penggunaan Whatsmeow tidak memerlukan biaya Cloud API per pesan, tetapi unofficial dan bisa mengalami pencabutan sesi/pembatasan nomor.

## Android produksi

Build APK release dengan `-PapiBaseUrl=https://DOMAIN`, lalu tandatangani memakai keystore privat melalui Android Studio atau signing config CI yang khusus distribusi Android. Workflow saat ini menghasilkan debug APK untuk pengujian; tidak menyimpan keystore dan tidak melakukan auto-publish Play Store. Session Android berada di memori, bukan penyimpanan plaintext.

## Upgrade ke struktur backend/frontend dan RBAC

Build dari folder baru memakai Dockerfile `apps/backend/Dockerfile` dan `apps/frontend/Dockerfile`. Nama service Compose `api`/`web` dan variabel image tetap dipertahankan agar konfigurasi VPS tidak perlu berganti.

Jalankan `migrate`, lalu `seed` sekali saat upgrade. Migrasi 003 memindahkan role akun lama ke tabel relasi dan mempertahankan password serta permission ekuivalennya. Pada versi terdahulu akun OTP dibuat saat login terverifikasi. Versi sekarang menggunakan sesi kontak terpisah tanpa membuat akun; lihat migrasi 009 dan panduan kontak supir.

Kontrak sesi sekarang `{token,user:{user_id,name,phone,roles,permissions}}`; backend, frontend, dan Android perlu diperbarui bersama. Token lama tidak berlaku, sehingga user perlu login kembali. Migrasi 003 menghapus kolom `users.role`: image backend lama **tidak kompatibel** dengan schema baru. Untuk upgrade ini gunakan maintenance window dan rencana restore teruji; rollback image otomatis pada deploy script tidak cukup untuk mengembalikan versi sebelum RBAC. Seed tidak dijalankan pada setiap deploy produksi; role default harus diinisialisasi saat bootstrap; migrasi 009 menyalin konfigurasi lama ke default sesi kontak saat upgrade.

## Upgrade nama project dan audit

Project memakai nama Mini ERP dan deployment baru memakai `/opt/mini-erp`. Untuk instalasi lama, pertahankan `COMPOSE_PROJECT_NAME` existing agar tidak membuat volume database baru; rename source/image tidak memigrasikan volume. Jalankan migrasi 005 sebelum menjalankan backend baru. Sediakan kapasitas dan backup untuk audit aktivitas penting dan perubahan data. Pembacaan rutin masuk log teknis API dengan rotasi Docker 3 × 10 MB; riwayat audit database tetap disimpan. Panduan modul dan audit ada di `docs/backend-modules.md` dan `docs/audit-log.md`.

Frontend membaca `API_BASE_URL` saat runtime pada server Next.js. Gunakan origin tanpa slash akhir atau `/api/v1`, misalnya `https://domain.backend.com`. Dalam Compose, default `http://api:8080` memakai jaringan internal Docker; browser tetap mengakses proxy `/api/v1` pada domain frontend agar sesi cookie tetap same-origin. `API_INTERNAL_URL` masih diterima sebagai fallback untuk instalasi lama.

Jika frontend diakses lewat beberapa domain, isi `WEB_ALLOWED_ORIGINS` dengan origin tambahan dipisahkan koma. `WEB_ORIGIN` tetap origin utama. Pencocokan exact scheme/host/port; tidak ada wildcard atau localhost otomatis di production. Origin browser asli diteruskan proxy untuk pemeriksaan request yang memakai session cookie.

## IP audit melalui reverse proxy

Caddy production meneruskan `/api/*`, `/healthz`, dan `/swagger/*` ke alias backend `api-proxy` pada jaringan internal `audit_proxy`. Caddy menggunakan alamat koneksi asal untuk `X-Forwarded-For`; backend hanya mempercayai `AUDIT_PROXY_IP`, bukan seluruh jaringan Docker. `AUDIT_PROXY_SUBNET`, `AUDIT_PROXY_IP`, dan `AUDIT_API_IP` harus konsisten dan tidak bertabrakan dengan jaringan lain. Jalankan ulang Compose untuk perubahan environment/network; restart saja tidak cukup.

Header `X-Real-IP` dan `Forwarded` dari klien tidak dipakai. Setup ini untuk edge Caddy langsung. Jika ada Cloudflare/CDN/load balancer di depannya, alamat yang terlihat adalah peer proxy tersebut sampai trust boundary tambahan dikonfigurasi secara eksplisit. IP dari browser tidak dipercaya begitu saja. Data audit historis tetap utuh.

Alamat backend pada network audit juga ditetapkan (`AUDIT_API_IP`, default `172.30.250.3`) agar Docker tidak mengalokasikan IP gateway kepada backend. Jika subnet diubah, sesuaikan kedua IP di dalam subnet tersebut.

## Memakai image terbaru untuk bootstrap

Setelah job images berhasil, tag latest menunjuk image main terbaru yang lulus test dan smoke test. Untuk setup awal tanpa menyalin SHA, gunakan:

```dotenv
API_IMAGE=ghcr.io/dirhamtriyadi/mini-erp-logistic-api:latest
WEB_IMAGE=ghcr.io/dirhamtriyadi/mini-erp-logistic-web:latest
```

Kemudian jalankan urutan bootstrap di atas (pull, database, migrate, seed, api/web/caddy). Tag latest tidak otomatis memperbarui container yang sedang berjalan; pull/recreate atau workflow deploy tetap diperlukan. Auto-deploy tetap menggunakan tag SHA dan menulis tag SHA ke .env setelah berhasil agar versi yang sedang dipakai dan rollback tetap jelas. Tag latest baru tersedia setelah workflow yang menerbitkannya sukses.
