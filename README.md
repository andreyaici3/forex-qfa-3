# Forex QFA API

Backend REST API untuk aplikasi Forex QFA. Project ini menyediakan autentikasi pengguna, pengelolaan akun MetaTrader, channel, dan subscription. API dibuat dengan Go dan Gin, menggunakan PostgreSQL, JWT, serta dokumentasi Swagger.

Sejak overhaul ini, satu binary juga menyajikan frontend React/Vite yang di-embed ke dalam binary (sumber ada di `frontend/`). API `/api/v1` dan Swagger tetap tersedia seperti sebelumnya sehingga frontend lain tetap bisa mengonsumsi API.

## Fitur

- Registrasi, login, dan autentikasi berbasis JWT.
- Pengelolaan akun MetaTrader 5 milik pengguna. Password akun dienkripsi menggunakan AES-256-GCM.
- Pengelolaan channel dan subscription code oleh admin.
- Redeem code dan pengelolaan subscription pengguna.
- Migrasi database yang di-embed dan dapat dijalankan saat aplikasi mulai.
- Middleware request ID, logging, recovery, dan konfigurasi CORS.
- Frontend React/Vite di-embed di dalam binary yang sama, disajikan di `/` dengan SPA fallback.
- Swagger UI tetap tersedia di `/swagger/index.html`.

## Teknologi

- Go 1.26.3
- Gin
- PostgreSQL dengan pgx
- JWT
- golang-migrate
- Swagger
- Frontend React 19 + Vite 7 (di-embed ke binary)
- Docker

## Persyaratan

- Go 1.26.3 atau versi kompatibel dengan `go.mod`.
- PostgreSQL 12 atau lebih baru.
- Docker dan Docker Compose (opsional, untuk build dan menjalankan image).

## Menjalankan secara lokal

1. Salin konfigurasi contoh:

   ```bash
   cp .env.example .env
   ```

2. Atur nilai `.env`, terutama `DB_*`, `JWT_SECRET`, dan `MT5_CREDENTIALS_KEY`. Buat secret dengan:

   ```bash
   openssl rand -base64 32
   ```

   Gunakan hasilnya untuk `MT5_CREDENTIALS_KEY`. `JWT_SECRET` harus memiliki panjang minimal 32 byte. Pastikan database PostgreSQL sudah tersedia dan nilai `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASS`, dan `DB_NAME` sesuai.

3. Unduh dependency dan jalankan API:

   ```bash
   go mod download
   go run ./cmd/api
   ```

   Aplikasi membaca `.env` bila tersedia, menghubungkan ke PostgreSQL, dan menjalankan migrasi otomatis jika `DB_AUTO_MIGRATE=true`. Endpoint API tersedia di `http://localhost:8080`, frontend di `http://localhost:8080/`, dan Swagger UI di `http://localhost:8080/swagger/index.html`.

## Build single binary (frontend + API)

Frontend berada di `frontend/` dan hasil build-nya disimpan di `internal/web/dist/` lalu di-embed ke binary lewat `//go:embed all:dist`.

```bash
# Sekali saja (atau setelah dependency frontend berubah)
make frontend-install

# Build frontend + binary Linux tunggal di bin/api
make build-binary
# alias dari perintah di atas
make build-all
```

`make build-binary` otomatis menjalankan `frontend-build` terlebih dahulu, jadi perubahan di `frontend/src/` ikut masuk ke binary. Hasil build frontend juga di-commit di `internal/web/dist/` sehingga `go build ./cmd/api` tetap bekerja tanpa Node/Yarn.

Untuk development frontend dengan hot reload, jalankan backend lalu:

```bash
cd frontend
corepack yarn start
```

Vite mem-proxy `/api` ke `http://localhost:8080` (lihat `frontend/vite.config.mjs`).

## Menjalankan dengan Docker Compose

Compose memakai `.env` dan memetakan port host dari `API_PORT` (default `8080`) ke port `8080` container. Sebelum build, siapkan `.env` seperti langkah di atas dan buat binary Linux:

```bash
make build-binary
docker compose up --build -d
```

> `Dockerfile` menyalin `bin/api` yang sudah dibangun; build image langsung tanpa langkah `make build-binary` akan gagal jika binary belum ada. Konfigurasi Compose saat ini hanya mendefinisikan service API, jadi PostgreSQL perlu disediakan secara terpisah.

Untuk menghentikan service:

```bash
docker compose down
```

## Konfigurasi lingkungan

| Variabel | Default contoh | Keterangan |
|---|---|---|
| `APP_NAME` | `forex-executor` | Nama aplikasi. |
| `APP_ENV` | `development` | Lingkungan: `development`, `staging`, atau `production`. |
| `LOG_LEVEL` | `debug` | Level log: `debug`, `info`, `warn`, atau `error`. |
| `TRADING_MODE` | `paper` | Mode `paper` atau `live`. |
| `ALLOW_LIVE_TRADING` | `false` | Harus `true` untuk mengaktifkan `TRADING_MODE=live`. |
| `DB_HOST`, `DB_PORT` | `localhost`, `5432` | Host dan port PostgreSQL. |
| `DB_USER`, `DB_PASS`, `DB_NAME` | `postgres`, `postgres`, `forex_qfa_2` | Kredensial dan nama database. |
| `DB_SSLMODE` | `false` di `.env.example` | Mode SSL PostgreSQL; untuk driver umumnya gunakan `disable` atau `require`. |
| `DB_MAX_CONNS`, `DB_MIN_CONNS` | `10`, `2` | Batas koneksi pool database. |
| `DB_AUTO_MIGRATE` | `true` | Jalankan migrasi embedded saat startup. |
| `JWT_SECRET` | — | Secret JWT, minimal 32 byte. |
| `JWT_ACCESS_TOKEN_TTL` | `15m` | Durasi token, format `time.Duration` Go. |
| `ALLOWED_ORIGINS` | `http://localhost:3000,http://localhost:5173` | Daftar origin browser, dipisahkan koma. Kosong berarti request lintas origin ditolak. |
| `MT5_CREDENTIALS_KEY` | — | Kunci AES-256-GCM dalam Base64, harus decode menjadi 32 byte. |
| `SIGNAL_API_KEY` | — | Static API key untuk header `X-API-KEY` pada `POST /api/v1/signals/ingest`. |
| `API_PORT` | `8080` | Port host yang dipakai Docker Compose. |
| `VERSION` | `latest` | Tag image pada Docker Compose dan Makefile. |

Nilai aktual pada file `.env` harus disesuaikan untuk lingkungan Anda. Jangan gunakan secret contoh untuk deployment.

## Endpoint API

Base path: `/api/v1`. Route yang memerlukan autentikasi menerima header:

```http
Authorization: Bearer <access_token>
```

| Method | Endpoint | Akses |
|---|---|---|
| `GET` | `/health` | Publik; pemeriksaan kesehatan aplikasi. |
| `POST` | `/api/v1/auth/register` | Publik; registrasi pengguna. |
| `POST` | `/api/v1/auth/login` | Publik; login dan mendapatkan token. |
| `GET` | `/api/v1/auth/me` | Pengguna terautentikasi. |
| `POST`, `GET` | `/api/v1/metatrader/accounts` | Pengguna terautentikasi; akun milik sendiri. |
| `GET`, `PUT`, `DELETE` | `/api/v1/metatrader/accounts/{id}` | Pengguna terautentikasi; akun milik sendiri. |
| `POST`, `GET` | `/api/v1/channels` | Admin. |
| `GET`, `PUT`, `DELETE` | `/api/v1/channels/{id}` | Admin. |
| `POST`, `GET` | `/api/v1/channels/{id}/codes` | Admin; membuat dan melihat kode subscription. |
| `DELETE` | `/api/v1/subscription-codes/{id}` | Admin; mencabut kode. |
| `POST`, `GET`, `DELETE` | `/api/v1/channels/{id}/subscriptions` | Admin; menetapkan, melihat, atau mencabut subscription. Pencabutan menerima `userID` sebagai query parameter. |
| `POST` | `/api/v1/subscriptions/redeem` | Pengguna terautentikasi; redeem kode. |
| `GET` | `/api/v1/subscriptions` | Pengguna terautentikasi; melihat subscription sendiri. |
| `POST` | `/api/v1/signals/ingest` | Publik dengan header `X-API-KEY`; menerima payload entry signal atau `hit_tp`. |
| `GET` | `/api/v1/admin/signals` | Admin; melihat riwayat signal yang tercatat. |
| `GET` | `/api/v1/admin/signals/{id}` | Admin; detail signal beserta riwayat hit TP. |

Format body, parameter, dan skema respons lengkap tersedia di Swagger UI pada `http://localhost:8080/swagger/index.html` setelah aplikasi berjalan.

Contoh registrasi dan login:

```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H 'Content-Type: application/json' \
  -d '{"name":"Nama Pengguna","email":"user@example.com","password":"password-anda"}'

curl -X POST http://localhost:8080/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"user@example.com","password":"password-anda"}'
```

## Migrasi database

Secara default migrasi dijalankan otomatis saat startup. Untuk menjalankan manual, pastikan `.env` berisi koneksi database yang valid, lalu gunakan target Makefile berikut (membutuhkan `migrate` CLI):

```bash
make migrate-up
make migrate-version
make migrate-down
make migrate-create name=create_example
```

Migrasi SQL berada di `internal/migrations` dan di-embed ke dalam binary. Jika menjalankan migrasi terpisah, set `DB_AUTO_MIGRATE=false` pada service API.

## Build binary dan image

```bash
make build-binary
make docker-build VERSION=latest
```

Secara default binary dibangun untuk Linux `amd64`. Ubah arsitektur dengan `GOARCH`, misalnya `make build-binary GOARCH=arm64`. Image memakai base image distroless dan berjalan sebagai pengguna non-root.

## Struktur project

```text
cmd/api/                 Entry point
internal/bootstrap/      Inisialisasi dependency dan aplikasi
internal/auth/           Autentikasi, user, JWT
internal/metatrader5/    Akun MetaTrader dan enkripsi kredensial
internal/channel/        Pengelolaan channel
internal/subscription/   Subscription dan redemption code
internal/database/       Koneksi PostgreSQL dan runner migrasi
internal/migrations/     File migrasi SQL embedded
internal/http/           Router, middleware, dan format respons
docs/                    Spesifikasi Swagger
```

## Lisensi

Belum ada file lisensi di repository ini.
