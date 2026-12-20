# Development melalui jaringan lokal

## Konfigurasi

Isi `.env` dengan IP Wi-Fi laptop/server (cek `ip -br -4 address`):

```dotenv
LAN_HOST=192.168.1.34
API_BASE_URL=http://api:8080
```

Jalankan dari root monorepo:

```bash
docker compose -f compose.yaml -f compose.override.yaml up -d --build
```

`compose.override.yaml` mempublikasikan gateway Caddy pada `0.0.0.0:3001` untuk web dan `0.0.0.0:8081` untuk API. Container web/API tidak lagi dipublikasikan langsung. Origin publik diatur menggunakan `LAN_HOST`. Environment `WEB_ORIGIN` juga diteruskan ke Next.js untuk mengizinkan hostname LAN pada `allowedDevOrigins`. Jangan menggunakan wildcard semua host. Setelah mengubah IP/environment, recreate service dengan `up -d --build`; `restart` saja tidak mengubah environment container.

Pada HP yang berada di jaringan yang dapat menjangkau laptop:

- Web: `http://192.168.1.34:3001`
- Health API: `http://192.168.1.34:8081/healthz`
- Swagger: `http://192.168.1.34:8081/swagger/index.html`

Root API `http://192.168.1.34:8081` memang mengembalikan 404 karena tidak memiliki halaman. Itu berbeda dengan timeout/connection refused. Request browser yang mengubah data harus berasal dari `WEB_ORIGIN`, `API_PUBLIC_ORIGIN`, atau daftar tambahan `WEB_ALLOWED_ORIGINS`. Override development mengizinkan IP LAN serta `http://localhost:3001` dan `http://127.0.0.1:3001`, sehingga login, CRUD, dan logout bisa dipakai dari ketiganya.

## Format base URL

Base URL konfigurasi selalu origin: `http://domain.backend.com` atau `https://domain.backend.com`, tanpa slash akhir dan tanpa `/api/v1`. Path API ditambahkan oleh aplikasi. Slash root yang tidak sengaja diberikan dinormalisasi; path/query/credential ditolak.

Frontend memakai `API_BASE_URL` di **server Next.js**, bukan di JavaScript browser. Dalam Docker gunakan `http://api:8080`; jika backend di server terpisah gunakan `https://domain.backend.com`. Pada Compose, browser mengirim request `/api/v1` ke gateway yang meneruskannya langsung ke backend dengan IP koneksi asal. Proxy Next.js tetap tersedia sebagai fallback ketika frontend dijalankan tanpa gateway, tetapi tidak meneruskan klaim IP dari browser yang belum dipercaya. Untuk Next.js tanpa Docker, set `API_BASE_URL=http://localhost:8081`, `WEB_ORIGIN=http://192.168.1.34:3001`, lalu jalankan `npm run dev -w apps/frontend -- --port 3001`. `DEV_ALLOWED_HOSTS` opsional menerima hostname tambahan dipisahkan koma untuk aset dev Next.js; ini tidak mengubah aturan origin login backend.

Android menggunakan `-PapiBaseUrl` untuk semua varian. Contoh debug HP, dari `apps/mobile`:

```bash
./gradlew assembleDebug -PapiBaseUrl=http://192.168.1.34:8081
```

Release memakai HTTPS dan perlu signing key untuk distribusi:

```bash
./gradlew assembleRelease -PapiBaseUrl=https://domain.backend.com
```

Output APK: `app/build/outputs/apk/debug/app-debug.apk` dan `app/build/outputs/apk/release/app-release-unsigned.apk`. Build ulang diperlukan setelah mengubah URL Android. Untuk emulator pakai `http://10.0.2.2:8081`; USB dapat memakai `adb reverse tcp:8081 tcp:8081` dengan `http://127.0.0.1:8081`. Gunakan HTTP hanya pada debug; release menolak URL HTTP.

## Diagnosis koneksi

1. Buka `/healthz` dari browser HP. Jika timeout/connection refused, catat IP Wi-Fi HP dan pesan error; pastikan tidak menggunakan guest Wi-Fi atau isolasi antar-client. Periksa rute/VPN bila aktif. Jangan menganggap HTML web gagal akibat CORS sebelum memeriksa koneksi.
2. Pada host, jalankan `curl --noproxy '*' http://192.168.1.34:8081/healthz` dan cek port dengan `ss -ltn`. Keberhasilan dari host tidak membuktikan lalu lintas dari HP diizinkan router/firewall.
3. Jika HTML terbuka tetapi JavaScript/HMR 403, cek `WEB_ORIGIN` di container web dan `allowedDevOrigins`. Perubahan Next.js config memerlukan rebuild image pada konfigurasi Docker dev ini.
4. Periksa firewall host/Docker serta isolasi AP/router jika HP tetap tidak dapat menjangkau endpoint. Jangan mematikan firewall atau membuka port database sebagai cara memperbaiki akses web/API.

Saat diperiksa, host memakai `192.168.1.34/24`, web dan API bind ke semua interface, halaman web/health/Swagger menghasilkan HTTP 200. Request aset Next.js dengan Origin LAN sebelumnya 403; setelah konfigurasi diperbaiki menjadi 200, sedangkan origin asing tetap 403. Setelah perbaikan routing di bawah, pengguna mengonfirmasi web dan /healthz dapat dibuka dari Android.

## Konflik rute Tailscale pada host ini

Android berada di `192.168.1.7`. Sebelum perbaikan, `ip route get 192.168.1.7` memilih `tailscale0` (table 52, sumber `100.119.108.1`) karena Tailscale mengiklankan subnet `192.168.1.0/24` yang sama dengan Wi-Fi lokal. Ping ke HP gagal 100% meskipun kedua perangkat berada pada LAN yang sama.

Pada profil Wi-Fi host `DirhamTzy 5G` telah ditambahkan policy routing berikut agar subnet lokal memilih main routing table sebelum aturan Tailscale:

```bash
nmcli connection modify 'DirhamTzy 5G' +ipv4.routing-rules 'priority 2500 to 192.168.1.0/24 table 254'
nmcli device reapply wlan0
```

Ini perubahan konfigurasi host, bukan container. Setelah diterapkan, rute ke HP menjadi `192.168.1.7 dev wlan0 src 192.168.1.34` dan ping berhasil. Subnet VPN `192.168.10.0/24` tetap melalui Tailscale. Selama profil Wi-Fi ini aktif, tujuan `192.168.1.0/24` diprioritaskan ke LAN lokal, termasuk jika ada subnet remote yang menggunakan rentang sama.

Untuk membatalkan pengecualian ini bila jaringan berubah:

```bash
nmcli connection modify 'DirhamTzy 5G' -ipv4.routing-rules 'priority 2500 to 192.168.1.0/24 table 254'
nmcli device reapply wlan0
```

Referensi konfigurasi: [Next.js allowedDevOrigins](https://nextjs.org/docs/app/api-reference/config/next-config-js/allowedDevOrigins), [NetworkManager routing-rules](https://networkmanager.dev/docs/api/latest/settings-ipv4.html).

`WEB_ALLOWED_ORIGINS` adalah daftar origin lengkap yang dipisahkan koma; skema, hostname, dan port harus cocok. Contoh `.env`: `WEB_ALLOWED_ORIGINS=http://localhost:3001,http://127.0.0.1:3001`. Ini berbeda dari `allowedDevOrigins` Next.js yang hanya mengatur aset dev. Jangan menggunakan wildcard atau meneruskan Origin palsu di proxy. Production tidak otomatis mengizinkan localhost/LAN; tambahkan hanya origin frontend yang benar-benar digunakan. Setelah perubahan env, recreate API dengan `docker compose -f compose.yaml -f compose.override.yaml up -d --build --no-deps api`.

## IP klien pada audit

Gateway development melayani port web dan API sekaligus. Header `X-Forwarded-For` ditimpa dengan alamat TCP peer oleh Caddy; Gin hanya mempercayai IP gateway pada network `audit_proxy`. Karena alamat dan port publik tidak berubah, konfigurasi Android tidak perlu diganti. Rate limit login juga menggunakan IP klien yang sama.

`AUDIT_PROXY_SUBNET` default `172.30.250.0/29` dan `AUDIT_PROXY_IP` default `172.30.250.2`. Jika subnet bentrok dengan jaringan lain, ubah subnet serta kedua IP bersama di `.env` lalu recreate service. Jangan memakai subnet yang sama untuk dua stack Compose yang berjalan bersamaan. Di luar Compose, `TRUSTED_PROXIES` menerima daftar IP/CIDR proxy tepercaya; jika kosong semua forwarded IP diabaikan.

Untuk klien Wi-Fi, IP yang benar dapat berupa `192.168.1.7`. Akses melalui internet biasanya menunjukkan IP publik/NAT klien, sedangkan localhost, Docker Desktop, VPN, atau proxy tambahan dapat membuat gateway melihat IP perantara. IP publik tidak dapat diambil hanya dari header browser. Konfigurasi ini menargetkan Caddy sebagai edge langsung; jika memakai CDN/load balancer tambahan, batas kepercayaannya perlu dikonfigurasi khusus.

Audit lama tidak ditulis ulang. Jalur proxy Next.js standalone tanpa gateway tetap dapat mencatat IP server Next.js; gunakan gateway untuk audit alamat klien pada deployment ini.

Alamat backend pada network audit juga ditetapkan (`AUDIT_API_IP`, default `172.30.250.3`) agar Docker tidak mengalokasikan IP gateway kepada backend. Jika subnet diubah, sesuaikan kedua IP di dalam subnet tersebut.
