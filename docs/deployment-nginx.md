# Deployment di belakang Nginx host

Gunakan mode ini jika Nginx host sudah menangani port 80/443 untuk website lain. Alur: browser/Android → Nginx HTTPS → 127.0.0.1:8088 → Caddy HTTP → Next.js/Gin. Database dan API tidak dibuka langsung. Konfigurasi mode Caddy edge langsung tetap tersedia untuk VPS tanpa reverse proxy lain.

## File yang perlu disalin

Dari laptop setelah `git pull`, salin `compose.production.yaml` dan `compose.nginx.yaml` ke `/opt/mini-erp/`, serta `infra/Caddyfile.nginx`, `infra/logistics.nginx.conf`, dan `infra/deploy.sh` ke `/opt/mini-erp/infra/`. Workflow CI juga menyalin file tersebut; tidak mengubah konfigurasi Nginx host secara otomatis.

## Environment server

Pertahankan credential, domain, dan image yang sudah ada. Tambahkan (DEPLOY_PROXY tanpa tanda kutip):

```dotenv
DEPLOY_PROXY=nginx
NGINX_UPSTREAM_PORT=8088
NGINX_TRUSTED_PROXIES="GATEWAY_DEFAULT GATEWAY_AUDIT"
```

Ganti dua gateway dengan alamat yang benar-benar dilaporkan Docker:

```bash
docker network inspect mini-erp_default mini-erp_audit_proxy --format '{{range .IPAM.Config}}{{.Gateway}} {{end}}'
```

Jangan memakai subnet luas seperti private_ranges atau 0.0.0.0/0. Caddy hanya menerima klaim X-Forwarded-For dari alamat gateway host yang disebutkan. Nginx mengganti header itu dengan `$remote_addr`; Caddy meneruskan `{http.request.client_ip}` yang sudah divalidasi kepada backend. Gin hanya mempercayai IP Caddy di jaringan audit. Jika ada CDN/proxy tambahan di depan Nginx, konfigurasi real-IP pada Nginx perlu ditinjau terpisah. Tidak ada perubahan audit lama.

`API_BASE_URL=http://api:8080`, `DOMAIN=logistics.triyadi.dev`, `WEB_ORIGIN=https://logistics.triyadi.dev` tetap. Jika Compose project name atau subnet berubah, sesuaikan nama network/gateway. Compose >= 2.24.4 diperlukan untuk tag !override agar port 80/443 tidak ikut dipublikasikan.

## Jalankan Caddy tanpa mengulang bootstrap

API/web/database sudah sehat dari bootstrap sebelumnya. Jalankan:

```bash
cd /opt/mini-erp
docker compose --env-file .env -f compose.production.yaml -f compose.nginx.yaml config --quiet
docker compose --env-file .env -f compose.production.yaml -f compose.nginx.yaml up -d --no-deps --wait caddy
curl -fsS http://127.0.0.1:8088/healthz
```

Hanya service Caddy yang dimuat ulang. Tidak perlu down, penghapusan volume, migrasi atau seed ulang. Untuk instalasi kosong, ikuti bootstrap production dengan menambahkan `-f compose.nginx.yaml` pada setiap perintah, setelah network/gateway yang diperlukan tersedia.

## Tambahkan virtual host Nginx

Pastikan DNS domain mengarah ke VPS dan port 8088 belum dipakai (`ss -ltnp '( sport = :8088 )'`). Cari direktori konfigurasi yang di-include dalam blok http Nginx:

```bash
nginx -T 2>&1 | grep -E 'include .*conf.d|include .*sites-enabled'
```

Jika `/etc/nginx/conf.d/*.conf` sudah di-include, salin file berikut sebagai virtual host baru (jangan menimpa konfigurasi website lain):

```bash
cp /opt/mini-erp/infra/logistics.nginx.conf /etc/nginx/conf.d/logistics.triyadi.dev.conf
nginx -t && systemctl reload nginx
```

Jika yang di-include hanya sites-enabled, gunakan sites-available dan buat symlink di sites-enabled sesuai layout server. Jika Nginx dipasang melalui panel atau service non-systemd, gunakan mekanisme reload yang sesuai.

File contoh merupakan HTTP bootstrap untuk domain logistics.triyadi.dev. Jika port upstream diubah, ubah proxy_pass juga. Setelah server HTTP domain terdaftar dan DNS benar, gunakan Certbot dengan plugin Nginx yang tersedia pada server:

```bash
certbot --nginx -d logistics.triyadi.dev --redirect
```

Perintah itu menerbitkan sertifikat dan mengonfigurasi HTTPS/redirection di Nginx. Jika sertifikat sudah dikelola panel atau wildcard, pasang lokasi proxy yang sama pada blok HTTPS domain melalui mekanisme pengelola sertifikat tersebut. Jangan memasang dua virtual host dengan server_name sama atau menghentikan Nginx. Login baru dipakai setelah HTTPS siap karena cookie production Secure.

Buka `https://logistics.triyadi.dev` dan `/healthz`. Caddy pada mode ini tidak menerbitkan sertifikat TLS. Nginx mempertahankan Origin/cookie dan membatasi request body 1 MB sesuai API.

## Deploy berikutnya

`infra/deploy.sh` membaca DEPLOY_PROXY dari .env server dan menambahkan overlay compose.nginx.yaml saat nilainya nginx, termasuk pada rollback. Jangan menjalankan compose.production.yaml sendirian untuk recreate Caddy pada mode ini: tanpa overlay, Compose akan kembali mencoba port 80/443. Nginx host tetap dikelola terpisah; auto-deploy tidak mengganti virtual host maupun sertifikat.
