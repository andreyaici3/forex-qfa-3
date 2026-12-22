Tujuan:
membuat sebuah fitur untuk diisikan oleh admin, yang mana ketika user sudah mendaftarkan akun MT5 nya, admin akan membantu melakukan penyettingan mulai dari expired nya kapan, dan menghubungkan ke bridge nya, nah setiap akun metatrader5 itu akan memiliki maximal 1 bridge yang akan di setting oleh admin. flow nya adalah admin melakukan setting bridge pada akun metatrader5 user, dalam form itu admin akan mengisikan nama server dan dns/ip, ada path setelah ip atau ngga, selain ip/dns ada juga portnya, nah port ini tidak boleh bentrokan dengan akun MT5 siapapun didalam hostname / dns / ip yang sama. nah pada database juga menyimpan sebuah secret key, nanti nya ini akan digenerate oleh sistem juga. jadi ketika admin menambahkan setidaknya sistem akan generate sebuah secret key dengan bisa dirotasi kapan saja, rotasi ini hanya bisa dilakukan oleh admin saat ini.

katakanlah sudah, nantinya akan ada enpoint untuk download sebuah environment dengan isi konten seperti berikut

//Mulai Isi File
# --- Server ---------------------------------------------------------------
MT5_HOST=127.0.0.1
MT5_PORT=8050

# --- MT5 ------------------------------------------------------------------
# Path ke terminal64.exe. Kosongkan untuk autodetect.
# Contoh: C:\Program Files\MetaTrader 5\terminal64.exe
MT5_TERMINAL_PATH=C:\Program Files\MetaTrader 5\terminal64.exe

# Login otomatis (opsional). Kosongkan bila sudah login manual di terminal.
#MT5_LOGIN=414663150
#MT5_PASSWORD=ITClub430724$
#MT5_SERVER=Exness-MT5Trial6

MT5_TIMEOUT_MS=15000
MT5_RETRY_ATTEMPTS=3
MT5_RETRY_DELAY_S=1.0

# --- Reconnect otomatis ---------------------------------------------------
# Seberapa sering (detik) terminal MT5 dicek masih hidup.
# Kalau terminal ditutup, bridge tetap hidup & otomatis menyambung ulang.
MT5_RECONNECT_PROBE_INTERVAL_S=5

# --- Trailing stop --------------------------------------------------------
# Interval pengecekan trailing dalam milidetik.
MT5_TRAILING_INTERVAL_MS=1000

# --- Tick stream (WebSocket) ---------------------------------------------
# Interval polling tick dalam milidetik.
MT5_STREAM_INTERVAL_MS=250
# Jumlah maksimal simbol yang dipoll bersamaan.
MT5_STREAM_MAX_SYMBOLS=40
# Ukuran antrean per klien WebSocket (tick yang menumpuk akan dibuang).
MT5_STREAM_CLIENT_QUEUE_SIZE=200

# --- Trading defaults -----------------------------------------------------
MT5_DEFAULT_MAGIC=20260101
MT5_DEFAULT_DEVIATION_POINTS=20
MT5_DEFAULT_COMMENT=mt5bridge

# --- Notifikasi -----------------------------------------------------------
# Notifikasi event trading (posisi/order) ke Telegram bot dan/atau webhook.
MT5_NOTIFY_ENABLED=true

# Telegram: token dari @BotFather + chat id tujuan.
# Isi KEDUA-duanya untuk mengaktifkan Telegram.
MT5_NOTIFY_TELEGRAM_TOKEN=8602383135:AAGS2F9HXa9SmZRNruc7HbAbzegli8kbHuY
MT5_NOTIFY_TELEGRAM_CHAT_ID=5262104600

# Webhook: URL yang menerima POST JSON tiap event.
#MT5_NOTIFY_WEBHOOK_URL=https://contoh.com/hook
# Dikirim sebagai header X-Webhook-Secret bila diisi.
#MT5_NOTIFY_WEBHOOK_SECRET=

# Timeout kirim notifikasi (detik) & ukuran antrean.
MT5_NOTIFY_TIMEOUT_S=5.0
MT5_NOTIFY_QUEUE_SIZE=200

# Event yang dikirim (pisahkan dengan koma). Kosongkan = semua event.
MT5_NOTIFY_EVENTS=position_opened,position_closed,order_cancelled,order_placed,order_modified,position_modified,trailing_started,trailing_sl_moved,trailing_stopped

# --- Instance tunggal -----------------------------------------------------
# Lock file supaya hanya satu bridge yang jalan per mesin (notifikasi jadi
# terkirim ganda & MT5 bentrok kalau dua instance aktif).
# Path relatif -> relatif ke folder proyek. Kosongkan untuk menonaktifkan.
MT5_INSTANCE_LOCK_FILE=run/bridge.lock
# true = bridge berhenti start kalau instance lain sedang jalan.
# false = tetap jalan, tapi ada peringatan di log dan /health.
MT5_STRICT_SINGLE_INSTANCE=false

# --- Logging --------------------------------------------------------------
# Log ditulis ke file (diputar otomatis) supaya folder proyek tetap rapi.
# Path relatif -> relatif ke folder proyek. Kosongkan = hanya ke console.
MT5_LOG_FILE=logs/bridge.log
# Ukuran maksimal satu file log sebelum diputar (byte).
MT5_LOG_MAX_BYTES=5000000
# Berapa file lama yang disimpan saat rotasi.
MT5_LOG_BACKUP_COUNT=3
# Level log: DEBUG, INFO, WARNING, ERROR.
MT5_LOG_LEVEL=INFO

# --- Security -------------------------------------------------------------
# API key instance ini. WAJIB di mode production (bridge berhenti start
# kalau kosong / < 16 karakter). Semua endpoint (termasuk /health) butuh
# header X-API-Key; WebSocket bisa lewat ?api_key= atau header.
# PENTING: tiap instance MT5 harus punya kunci BERBEDA, supaya request yang
# salah alamat tidak pernah mendarat di akun yang bukan miliknya.
MT5_API_KEY=8b1edd895e2d1e6ee572a7a22f2396ba3c501a136d956856
# Panjang minimum API key yang diterima di mode production.
MT5_API_KEY_MIN_LENGTH=16

# --- Mode aplikasi --------------------------------------------------------
# development -> /docs & /redoc aktif, API key opsional.
# production  -> /docs, /redoc, /openapi.json DIMATIKAN, API key wajib.
MT5_MODE=development

MT5_CORS_ORIGINS=["*"]

# --- Batas data -----------------------------------------------------------
MT5_MAX_CANDLES=5000
MT5_MAX_TICKS=5000
MT5_MAX_BULK_ORDERS=20

// Isi file selesai
nah coba sebaiknya kamu lakukan reasoning, mana yang perlu di generate oleh sistem, mana yang perlu diisi oleh admin. semua key itu harus bisa didecrypt karna nanti akan dipakai ketika request ke bridge.
jika sudah tambahkan tombol cek status dan cek saldo untuk mengecek status MT5 nya,


Aturan
- File yang harus kamu scan hanya dalam directori project ini dan tidak boleh keluar
- Jangan terlalu banyak melakukan test, biarkan saya yang langsung menguji
- jangan melakukan commit apapun
- jangan scan pola keluar

---

# Hasil analisis plan 003 (bridge per akun MT5)

## Maksud plan

Fitur admin untuk menyetting **bridge** pada akun MT5 milik user:

- 1 akun MT5 maksimal 1 bridge.
- Admin mengisi: expired, host/DNS/IP, path (opsional), port.
- Kombinasi `(host, port)` harus unik antar akun (tidak bentrok).
- Sistem generate **secret key** (API key bridge); rotasi hanya admin.
- Endpoint download file `.env` untuk bridge.
- Tombol **cek status** dan **cek saldo** MT5.

## Pembagian isi environment file

### Diisi admin (per bridge)

| Key | Keterangan |
| --- | --- |
| `MT5_HOST` | Di file env selalu statik `0.0.0.0` (bind address bridge). Host untuk komunikasi API ke bridge disimpan di database |
| `MT5_PORT` | Port, unik per host di database |
| `MT5_TERMINAL_PATH` | Path `terminal64.exe` (Windows), opsional |
| `MT5_LOGIN` / `MT5_PASSWORD` / `MT5_SERVER` | Diambil dari akun MT5 tersimpan saat render env (password di-decrypt). Admin tidak mengetik ulang |
| `MT5_TERMINAL_PATH`, notifikasi telegram/webhook | Per bridge, diisi admin (opsional) |

### Digenerate sistem

| Key | Keterangan |
| --- | --- |
| `MT5_API_KEY` | Secret key bridge. Disimpan terenkripsi (AES-256-GCM via `internal/metatrader5/cipher`). Rotasi = generate ulang + update DB |
| `MT5_DEFAULT_MAGIC` | Bisa default per akun/bridge |
| `MT5_INSTANCE_LOCK_FILE` / `MT5_LOG_FILE` | Diturunkan dari account id |

### Konstanta / default (tidak perlu disimpan di DB)

Timeout, retry, reconnect, trailing, stream, notify events, batas data, `MT5_CORS_ORIGINS`, dll. Cukup template dengan nilai default. `MT5_MODE` selalu `production` di file env yang di-generate (API key wajib, docs dimatikan).

### Enkripsi

Semua nilai sensitif (`MT5_API_KEY`, password, token telegram, webhook secret) disimpan **terenkripsi** dan didekripsi saat:

1. Generate file `.env`.
2. Request ke bridge (header `X-API-Key`).

## Task

### Task 1 - Migration `000006_create_metatrader_bridges` [x]
- Tabel `metatrader_bridges`: `id`, `account_id` (FK + UNIQUE), `host`, `path`, `port`, `api_key_encrypted`, `terminal_path`, `notify_telegram_token_encrypted`, `notify_telegram_chat_id`, `notify_webhook_url`, `notify_webhook_secret_encrypted`, `created_at`, `updated_at`.
- Tanpa kolom `expires_at` (expired tetap di `metatrader_accounts`).
- `host VARCHAR(255) NOT NULL`, `port INTEGER NOT NULL` dengan `CHECK (port BETWEEN 1 AND 65535)`.
- UNIQUE INDEX `metatrader_bridges_host_port_unique ON metatrader_bridges (LOWER(host), port)` sebagai pengaman terakhir (race condition).
- Down: `DROP TABLE metatrader_bridges`.
- Hasil: file `000006_create_metatrader_bridges.up.sql` + `.down.sql` dibuat; `embed_test.go` diupdate (10 -> 12 file); `go build`, `go vet`, `gofmt`, `go test ./internal/migrations/` pass.

### Task 2 - Model [x]
- `internal/metatrader5/model/bridge.go`: `Bridge` + field config opsional.
- Tag JSON: secret key tidak di-expose (`json:"-"`).
- Hasil: `Bridge{ID, AccountID, Host, Path *string, Port int, APIKeyEncrypted (json:"-"), TerminalPath *string, NotifyTelegramTokenEncrypted (json:"-"), NotifyTelegramChatID *string, NotifyWebhookURL *string, NotifyWebhookSecretEncrypted (json:"-"), CreatedAt, UpdatedAt}`; `gofmt`, `go build`, `go vet` pass.

### Task 3 - Repository [x]
- Interface + postgres: `Create`, `FindByAccountID`, `Update`, `Delete`, `FindByHostPort`.
- `FindByHostPort(ctx, host, port, excludeAccountID *uuid.UUID)` -> `(*model.Bridge, error)`:
  - `SELECT ... FROM metatrader_bridges WHERE LOWER(host) = LOWER($1) AND port = $2` (+ `AND account_id <> $3` bila exclude diisi).
  - Dipakai untuk cek bentrok sebelum insert/update (saat update, exclude bridge milik akun sendiri).
  - Return `nil, nil` bila tidak ada.
- `Create`/`Update` tetap menangani `pgconn.PgError` code `23505` pada constraint `metatrader_bridges_host_port_unique` -> error domain `ErrHostPortTaken` (fallback bila lolos pengecekan).
- Hasil: `bridge_repository.go` (interface + `ErrHostPortTaken`) dan `postgres_bridge_repository.go` dibuat; `gofmt`, `go build`, `go vet` pass.

### Task 4 - Service [x]
- Validasi host (wajib, trim, maks 255, tanpa skema `http://`), port (1-65535), path opsional.
- **Cek bentrok sebelum simpan**:
  - `Create`: `FindByHostPort(host, port, nil)` -> bila ada, return `ErrHostPortTaken` ("host/port sudah dipakai akun lain").
  - `Update`: `FindByHostPort(host, port, &accountID)` -> exclude diri sendiri.
  - Bila repository balik `23505` saat insert/update -> map ke `ErrHostPortTaken`.
- Generate secret key (`crypto/rand`, 32 byte hex) -> encrypt -> simpan.
- `RotateAPIKey` (admin).
- `RenderEnv(bridge, account)` -> string file `.env`:
  - Ambil `login`, `server` dari akun, dan `password` hasil `cipher.Decrypt(account.PasswordEncrypted)`.
  - `MT5_HOST`/`MT5_PORT`/`MT5_TERMINAL_PATH` dari bridge; `MT5_API_KEY` hasil decrypt dari bridge.
  - Notifikasi (telegram/webhook) dari bridge (decrypt yang terenkripsi).
  - Sisa key memakai default template.
- Hasil: `bridge_service.go` dibuat (`Create`, `Get`, `Update`, `Delete`, `RotateAPIKey`, `RenderEnv`, `BridgeAddress`); `AccountRepository` ditambah `FindByIDAnyOwner` (admin flow, tanpa filter owner) + implementasi postgres + mock test; `gofmt`, `go build`, `go vet`, `go test ./internal/metatrader5/...` pass.

### Task 5 - Handler admin-only (`RequireRole(RoleAdmin)`) [x]
- `POST /metatrader/accounts/:id/bridge`
- `GET /metatrader/accounts/:id/bridge`
- `PUT /metatrader/accounts/:id/bridge`
- `DELETE /metatrader/accounts/:id/bridge`
- `POST /metatrader/accounts/:id/bridge/rotate-key`
- `GET /metatrader/accounts/:id/bridge/env` (download file)
- Hasil: `bridge_handler.go` dibuat (`Create`, `Get`, `Update`, `Delete`, `RotateAPIKey`, `DownloadEnv`, error mapping 400/404/409/500); response create/rotate mengembalikan `api_key` plaintext sekali; env dikirim sebagai attachment `bridge-<account_id>.env`; `gofmt`, `go build`, `go vet` pass. Route + role guard didaftarkan di Task 7.

### Task 6 - Cek bridge [x]
- `GET /metatrader/accounts/:id/bridge/status` -> panggil `/health` bridge dengan `X-API-Key`.
- `GET /metatrader/accounts/:id/bridge/balance` -> panggil `/account/info` bridge (response account info: balance, equity, margin, dll).
- Error jelas bila bridge mati / timeout.
- Hasil: `model/bridge_status.go` (`BridgeHealth`, `BridgeIdentity`, `BridgeTerminal`, `BridgeSupervisor`, `BridgeAccountInfo`); `service/bridge_client.go` (`CheckStatus`, `CheckBalance`, `callBridge` dengan timeout 10s, header `X-API-Key`, limit body 1 MiB); `bridge_handler.go` method `CheckStatus` + `CheckBalance`; mapping `ErrBridgeUnreachable`/`ErrBridgeAuthFailed`/`ErrBridgeBadResponse` -> `502 Bad Gateway`. URL: `http://<host>:<port><path><endpoint>`. `gofmt`, `go build`, `go vet`, `go test ./internal/metatrader5/...` pass.

### Task 7 - Wiring [x]
- Router: daftarkan route baru.
- Bootstrap: wire repo, service, handler.
- Hasil: `registerBridgeRoutes` di `internal/http/router.go` (grup `/metatrader/accounts/:id/bridge` dengan `Authenticate()` + `RequireRole(RoleAdmin)`; route `:id` dari parent grup terbaca oleh `parseAccountID`); `NewRouter` menerima `bridgeHandler`; `bootstrap.go` membuat `bridgeRepository`, `bridgeSvc`, `bridgeHdl` dan meneruskannya ke router.

### Task 8 - Verifikasi [x]
- `go build ./...`, `go vet ./...`.
- Regenerate swagger.
- Cek manual bentrok: create bridge `host=A port=8050`, lalu create akun lain dengan `host=A port=8050` -> `409 Conflict`.
- Cek manual update: ubah bridge sendiri ke host/port yang sama -> tetap lolos (exclude diri sendiri).
- Pengujian manual lainnya oleh user (sesuai aturan: jangan banyak test).
- Hasil otomatis: `go build ./...` OK, `go vet ./...` bersih, `go test ./...` pass; swagger diregenerasi (`docs/docs.go`, `docs/swagger.json`, `docs/swagger.yaml`) dan memuat endpoint bridge. Pengujian HTTP nyata (bentrok host/port, status, saldo, download env) diserahkan ke user.

## Keputusan (sudah dijawab)

1. **Expired tetap di `metatrader_accounts.expires_at`** (nullable, sudah ada). Bridge tidak punya kolom expired sendiri.
2. **`MT5_LOGIN` / `MT5_PASSWORD` / `MT5_SERVER` diambil dari akun MT5 tersimpan** saat render env; `password_encrypted` di-decrypt dulu lewat cipher. Admin tidak mengetik ulang.
3. **Notifikasi (telegram/webhook) per bridge**, diisi admin pada form bridge (disimpan terenkripsi).

Konsekuensi:

- Migration bridge tidak perlu kolom `expires_at`.
- Form bridge admin berisi: `host`, `path`, `port`, `terminal_path`, `notify_telegram_token`, `notify_telegram_chat_id`, `notify_webhook_url`, `notify_webhook_secret` (semua opsional kecuali host/port).
- `RenderEnv` memerlukan `account` (login, server, password terdekripsi) + `bridge`.