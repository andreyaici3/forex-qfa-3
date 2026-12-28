# Plan: Channel, Subscription, dan Konfigurasi Member (MT5 + Strategy)

## Status

- [x] Pemahaman dan renungan tujuan fitur (bagian ini)
- [x] Jawaban open question oleh `user` (lihat §3.1)
- [ ] Eksekusi task — belum dimulai
- [ ] Verifikasi manual — belanja ke penguji (`user`)

File yang di-edit: dokumen ini saja. Tidak ada kode, migration, atau test yang diubah dalam sesi ini. Tidak ada commit.

---

## 1. Latar Belakang & Tujuan

1. **Setting MT5 & strategy dilakukan member.** Admin hanya mengelola bridge MT5 (scope lain, tidak diubah).
2. **1 strategy hanya dipakai di 1 channel**; 1 channel punya 1 subscription, dan 1 subscription mengikat 1 akun MT5 → pola: satu akun MT5 per member per channel (kaitan lewat FK).
3. **`telegram_id` opsional** — tidak semua signal berasal dari channel Telegram.
4. **Delete channel = hard delete, jangan diubah.** Konsekuensi: FK subscription/strategi ke `channels` harus jelas (`ON DELETE` dipilih dan didokumentasikan saat migrasi dibuat).
5. **`starts_at` boleh di masa depan** (jadwal mulai).
6. **Kedaluwarsa = member otomatis unsubscribe sendiri** tanpa aksi admin; subscription tetap tersimpan untuk riwayat (tidak hard delete), status aktif dihitung dari waktu saat ini.
7. **Strategy tetap ada** kalau subscription dibatalkan/dikeluarkan; penghubung channel ↔ akun MT5 ↔ strategy tetap berjalan (FK tetap).

### Konsekuensi desain dari keputusan di atas

- Kaitan strategi–channel: strategi milik akun MT5; satu strategy hanya untuk satu channel. Karena 1 channel = 1 subscription = 1 akun MT5, penanganan yang paling sederhana: kolom `channel_id` di `strategies` (nullable untuk data legacy) + unique, atau tabel relasi — pilih satu di Task C1.
- Subscription: keputusan 6 → validasi service cukup, tidak perlu kolom status; daftar subscription milik member menyaring yang aktif (`expires_at` belum lewat, `revoked_at` NULL).
- Unique: satu subscription aktif per (user, channel) tetap dicarikan (keputusan lama + 1 channel 1 subscription).
- Channel non-aktif: keputusan belum diambil — assign baru ditolak atau channel tetap bisa diisi signal? (lihat §7, pertanyaan tambahan).

Saat ini channel (`channels`) hanya punya CRUD dasar di sisi admin dan subscription lewat kode redeem/admin assign tanpa membatasi siapa yang boleh mengikuti signal. Fitur ini merapikan seluruh alur ke atas satu dasar: **channel Telegram adalah sumber signal**, lalu **member dikaitkan ke channel dengan masa berlaku**, lalu **member mengonfigurasi akun MT5 dan strategy yang dipakai untuk mengikuti signal dari channel tersebut**.

Tujuan:

1. Admin bisa CRUD channel, dengan `telegram_id` unik dan opsional (bisa channel tanpa telegram_id).
2. Admin bisa assign subscription ke member dengan jangka waktu tertentu; subscription punya akhir masa (`expires_at`) dan status aktif/non-aktif.
3. Member bisa mengatur (set) akun MT5 dan strategy miliknya untuk mengikuti signal dari channel yang berlangganan.
4. Semua aksi channel/subscription admin hanya untuk role `admin`; aksi milik member hanya untuk data miliknya sendiri.

### 1.1 Keputusan Produk (sudah dijawab `user`)

1. **Setting MT5 & strategy dilakukan member.** Admin hanya mengelola bridge MT5 (scope lain, tidak diubah).
2. **1 strategy hanya dipakai di 1 channel**; 1 channel punya 1 subscription dan 1 subscription mengikat 1 akun MT5 → pola: satu akun MT5 per member per channel (kaitan lewat FK).
3. **`telegram_id` opsional** — tidak semua signal berasal dari channel Telegram.
4. **Delete channel = hard delete, jangan diubah.** Konsekuensi: FK subscription/strategi ke `channels` harus jelas (`ON DELETE` dipilih dan didokumentasikan saat migrasi dibuat).
5. **`starts_at` boleh di masa depan** (jadwal mulai).
6. **Kedaluwarsa = member otomatis unsubscribe sendiri** tanpa aksi admin; subscription tetap tersimpan untuk riwayat (tidak hard delete), status aktif dihitung dari waktu saat ini.
7. **Strategy tetap ada** kalau subscription dibatalkan/dikeluarkan; penghubung channel ↔ akun MT5 ↔ strategy tetap berjalan (FK tetap).

Konsekuensi desain:

- Kaitan strategi–channel: strategi milik akun MT5, satu strategy hanya satu channel. Karena 1 channel = 1 subscription = 1 akun MT5, penanganan paling sederhana: kolom `channel_id` di `strategies` (nullable untuk data legacy) + unique, atau tabel relasi — dipilih di Task C1.
- Subscription: keputusan 6 → validasi service cukup, tanpa kolom status; daftar subscription milik member menyaring yang aktif (`expires_at` belum lewat, `revoked_at` NULL).
- Unique: satu subscription aktif per (user, channel) tetap dicarikan (keputusan lama + 1 channel 1 subscription).
- Channel non-aktif: belum diputuskan — assign baru ditolak atau channel tetap boleh langganan? (lihat §7, pertanyaan tambahan).

### Batasan yang sudah ada (jangan diulang dari nol)

| Perluasan ini | Konsekuensi praktis |
|---|---|
| Subscription sudah punya `Assign` (admin) dan `Redeem` (member) di `internal/subscription` | Perlu **extend**, bukan fitur baru. `Assign` sekarang menerima `expires_at` opsional; arahkan ke jangka waktu wajib dan tampilkan di response. |
| `channels` punya `telegram_id` unik (partial index `channels_telegram_id_unique`), `slug` unik, `is_active`, `created_by` | CRUD channel terbaru sudah terpasang di `internal/channel`; yang dibutuhkan adalah perbaikan kecil + ruang untuk alur subscription. |
| `strategies` punya `account_id` FK ke `metatrader_accounts`, `strategy_symbols` menyimpan `symbol`, `broker_symbol`, `enabled`, `lot`, TP/SL (000004 + 000005 `direction`) | "Setting strategy member" = pakai sistem strategy yang ada, bukan tabel baru. |
| Kredensial MT5 (password) dienkripsi AES-256-GCM; bridge & token server | Strategi berikut ini **tidak** menyimpan password MT5 baru. Koneksi MT5 tetap lewat mekanisme yang ada. |
| Router admin di `internal/http/router.go` memakai `RequireRole(authModel.RoleAdmin)`; member di `internal/subscription/handler` | Gerbang izin sudah ada; yang perlu dipastikan hanya untuk channel/subscription milik member. |

### Asumsi yang sudah berubah status (menjadi keputusan)

1. Setting MT5 & strategy: **member**, bukan admin (sudah dijawab — lihat §1.1).
2. Satu strategy per channel: **satu strategy hanya untuk 1 channel** (sudah dijawab — lihat §1.1).
3. `telegram_id` channel: **opsional** (sudah dijawab — lihat §1.1).
4. Delete channel: **hard delete, tidak diubah** (sudah dijawab — lihat §1.1); penting untuk menentukan `ON DELETE` pada FK di migration.
5. `starts_at` subscription: **boleh di masa depan** (sudah dijawab — lihat §1.1).
6. Kedaluwarsa: **member otomatis tidak lagi dianggap subscribe** (sudah dijawab — lihat §1.1); subscription tetap tersimpan untuk riwayat.
7. Strategy setelah subscription dibatalkan: **tetap ada**, FK channel/akun tidak dihapus (sudah dijawab — lihat §1.1).

---

## 2. Ruang Lingkup

### Dikelola

- CRUD channel (`name`, `slug`, `description`, `telegram_id`, `is_active`) + batas unik.
- Assignment subscription admin → member dengan `expires_at` (dan opsional `starts_at` default sekarang); cabut subscription (`revoked_at`), tanpa hapus riwayat.
- Member melihat subscription & channel yang ia langgani.
- Member: daftar/pilih akun MT5 dan strategy; strategi diikat ke channel/langganan sesuai keputusan (asumsi 2).
- Perbaikan kecil channel: memastikan `telegram_id` opsional, `is_active`, dan unik di lapisan service/handler (kode sudah mendukung sebagian; cek konsistensi request DTO).

### Tidak dikelola (dalam plan ini)

- Integrasi pengiriman signal ke MT5/bridge (pipeline trading, broker, order) — ada di area lain dan tidak diubah.
- Fitur notifikasi Telegram ke member.
- Payment/redeem berbayar; kode redeem tetap apa adanya.
- Role selain `admin`/`member`.
- Perubahan skema besar (mis. kolom baru massal) tanpa keputusan eksplisit.

---

## 3. Model Data (ringkas, berdasarkan kode & migration yang ada)

### `channels`

- `id` UUID PK, `name` varchar(100) not null, `slug` varchar(120) not null unik (lowercase), `description` text nullable, `telegram_id` varchar(100) nullable unik (partial, WHERE NOT NULL), `is_active` boolean default true, `created_by` FK `users.id` ON DELETE RESTRICT, `created_at`/`updated_at` timestamptz.
- Catatan: `telegram_id` bersifat **opsional** (tidak semua channel Telegram perlu id). Kalau kebutuhan product: `telegram_id` wajib, maka migration perlu `NOT NULL` dan validasi service.

### `subscriptions` (perlu dicek/diperbarui sesuai kode)

- `id`, `user_id`, `channel_id`, `source` (`redeem`/`admin_assign`), `code_id` nullable, `starts_at`, `expires_at` nullable, `revoked_at` nullable, `created_at`.
- Sumber penugasan: `admin_assign` (admin), `redeem` (member pakai kode).
- Aturan: satu (user, channel) boleh punya subscription aktif lebih dari satu kalau tidak ada unique constraint — **perlu keputusan**: sebaiknya unique partial `WHERE revoked_at IS NULL` (atau validasi service) agar tidak ada dobel aktif. `Assign` sudah menolak duplikat aktif (`ErrSubscriptionAlreadyActive`); pastikan `Redeem` juga konsisten.

### `metatrader_accounts` (existing, untuk MT5 member)

- Disiapkan/ diubah lewat `000002`. Kredensial terenkripsi. Kalau kolom keterkaitan channel belum ada, penambahan kolom adalah keputusan terpisah.

### `strategies` + `strategy_symbols` (existing)

- `strategies.account_id` FK `metatrader_accounts.id` ON DELETE CASCADE; `strategy_symbols` berisi `symbol`, `broker_symbol`, `enabled`, `lot`, TP/SL (`tp_mode`/`tp_value`, `sl_mode`/`sl_value`), unik (`strategy_id`, `symbol`), constraint di migration 000004/000005.
- Tidak ada kolom channel di tabel ini. Ikatan strategy–channel **harus** ditentukan dulu (lihat asumsi 2; opsi: kolom `channel_id` nullable di `strategies` + unique `(account_id, channel_id)`, atau tabel `strategy_channels`).

---

## 4. Batasan Keamanan & Validasi

- Semua endpoint channel/subscription admin: `Authenticate()` + `RequireRole(RoleAdmin)`.
- Aksi member: auth + pemfilteran `user_id` dari token (bukan dari request body). Jangan pernah menerima `user_id` dari body untuk operasi milik sendiri.
- ID path di-parse sebagai UUID; invalid → 400.
- Unik ditangani di DB (constraint) dan dipetakan ke 409 (`slug`, `telegram_id`, kode, duplikat subscription aktif). Jangan bergantung pada check-then-insert.
- `expires_at` harus masa depan jika diberikan; `expires_at < starts_at` → 400.
- `telegram_id`: trim, maks 100 char, tidak kosong setelah trim dianggap null (atau tolak — keputusan di task channel).
- Input string: trim, batas panjang sesuai kolom DB; validasi di service (source of truth), bukan hanya DTO.
- Error: sentinel errors di layer service, mapping di handler (pola yang sudah dipakai `internal/channel` dan `internal/subscription`).

---

## 5. API (usulan; konsisten dengan pola router yang ada)

Base: `/api/v1`, auth `Authorization: Bearer <token>`.

### Admin — Channel

| Method | Endpoint | Deskripsi |
|---|---|---|
| `POST` | `/channels` | Buat channel. Body: `name` (required), `slug` (required, `^[a-z0-9]+(-[a-z0-9]+)*$`), `description` (opsional), `telegram_id` (opsional, unik), `is_active` (opsional, default true) |
| `GET` | `/channels?limit=&offset=` | List channel (pagination, default 20, max 100) |
| `GET` | `/channels/:id` | Detail channel |
| `PUT` | `/channels/:id` | Update sebagian/total sesuai DTO; `telegram_id` null = hapus/lepas |
| `DELETE` | `/channels/:id` | Hapus channel (**hard delete** menurut keputusan). FK subscription/strategi harus didefinisikan saat migrasi (`ON DELETE`), dan perilakunya dipastikan sebelum task implementasi.

Kode error yang diharapkan: 400 validasi, 401, 403 non-admin, 404 not found, 409 unik, 500 internal.

### Admin — Assignment subscription

| Method | Endpoint | Deskripsi |
|---|---|---|
| `POST` | `/channels/:id/subscriptions` | Assign member: body `user_id` (required, UUID), `expires_at` (required, RFC3339 masa depan). Opsional `starts_at` (default sekarang). → 201 + subscription (`source=admin_assign`) |
| `GET` | `/channels/:id/subscriptions` | List subscription milik channel; status aktif/kedaluwarsa/cabut dihitung dari waktu (keputusan 6). Termasuk revoked untuk audit — cocok untuk admin.
| `DELETE` | `/channels/:id/subscriptions?user_id=` | Cabut subscription member di channel (set `revoked_at`, bukan delete). 404 jika tidak ada aktif |

Catatan: endpoint ini sudah ada di router (`adminChannelSubscriptions`) dengan `POST/GET/DELETE` dan `Assign`/`Revoke`; tugasnya **memperkuat validasi `expires_at` wajib, response, dan konsistensi** — bukan menambah route dari nol.

### Member

| Method | Endpoint | Deskripsi |
|---|---|---|
| `GET` | `/subscriptions` | Subscription **aktif** milik diri (`starts_at <= sekarang < expires_at`, `revoked_at` NULL) + nama/slug/telegram_id channel — sudah ada; tugas: pastikan filter ini (keputusan 6)
| `POST` | `/subscriptions/redeem` | Redeem kode (existing, tetap) |

### Member — MT5 & strategy (member yang melakukan setting)

| Method | Endpoint | Deskripsi |
|---|---|---|
| `GET`/`POST` | `/metatrader/accounts` | Lihat / buat akun MT5 milik diri (existing) |
| `GET`/`POST` | `/metatrader/accounts/:id/strategies` | Lihat / buat strategy milik akun MT5 itu (existing, `002`) |
| `PUT`/`DELETE` | `/metatrader/strategies/:id` | Ubah / hapus strategy milik akun MT5 itu (existing, `002`) |
| ikatan | — | Strategy diikat ke 1 channel lewat keputusan C1: (a) kolom `channel_id` di `strategies` + unique, atau (b) tabel relasi. Strategy hanya boleh diikat ke channel yang user punya subscription aktif; strategy tetap bila subscription dibatalkan (keputusan 7). |

Kalau keputusan (a): tambahkan migration `000007_add_channel_to_strategies` (`channel_id` UUID nullable untuk data legacy, FK `channels.id` dengan `ON DELETE` sesuai keputusan 4, unique `(account_id, channel_id)`), validasi service: subscription `(user, channel)` aktif dan `strategy.account_id` milik user yang sama.

---

## 6. Task (kecil, berurutan)

Tanda `[ ]` = belum. Selesai hanya setelah `go build ./...` dan `go vet` bersih (test ditanggung `user` sesuai aturan; boleh `go build`/`go vet`, jangan jalankan test berulang).

### Fase A — Channel (foundation)

- [ ] **A1 — Audit kode channel** baca `channel_handler.go`, `channel_service.go`, `postgres_channel_repository.go`, migration `000003`, DTO request. Tulis daftar celah (mis. DTO `UpdateChannelRequest` memaksa `name`/`slug` required sehingga update parsial tidak bisa; `telegram_id` opsional vs product; perilaku `DELETE` bila ada subscription). Output: daftar temuan + keputusan, tanpa kode.
- [ ] **A2 — Migration channel (bila perlu)**: `000007_...` hanya jika ada perubahan skema (mis. `telegram_id NOT NULL`, index untuk query subscription aktif/channel non-aktif). `down.sql` disertakan. Tidak ada perubahan migration kalau kode cukup.
- [ ] **A3 — Service channel**: pastikan `telegram_id` opsional & unik, `is_active` default true, validasi `slug`, `name` ≤100, `telegram_id` ≤100; perbaiki `Update` agar bisa partial (field pointer/`null` eksplisit) sesuai keputusan A1.
- [ ] **A4 — Handler/DTO channel**: sesuaikan request DTO (nama/slug tidak wajib untuk partial), mapping error (`ErrTelegramIDAlreadyExists` → 409, not found → 404, validasi → 400), logika `is_active`.
- [ ] **A5 — Router & permission**: pastikan `/channels` hanya admin (sudah ada di `internal/http/router.go`) dan jalur member tidak menulis channel. Untuk assignment/revoke, pastikan gerbang `RequireRole(RoleAdmin)` tetap ada (sudah ada di `registerSubscriptionRoutes`).
- [ ] **A6 — Manual check channel** (oleh `user`): `telegram_id` unik → 201; duplicate `telegram_id` → 409; duplicate `slug` → 409; update parsial; non-admin → 403; not found → 404.

### Fase B — Subscription & assignment admin

- [ ] **B1 — Satu subscription aktif per (user, channel)**: keputusan existing (1 channel 1 subscription). Terapkan konsisten di `Assign` dan `Redeem` (unique partial index bila perlu, atau validasi service). Dokumentasikan di §1.1.
- [ ] **B2 — Service assign**: `starts_at` opsional (default sekarang; boleh masa depan per keputusan 5, tapi `expires_at > starts_at`), `expires_at` wajib & `> starts_at` (tolak `ErrInvalidExpiry`), cek member & channel exist, cek channel aktif (keputusan: channel non-aktif ditolak), cek duplikat aktif → 409, set `source=admin_assign` dan `code_id = NULL`. Validasi di service sebagai sumber of truth; DTO boleh mengevaluasi ulang tapi jangan jadi satu-satunya.
- [ ] **B3 — Handler assign**: body `user_id` (UUID valid) + `expires_at` (RFC3339, required) dan `starts_at` (opsional); mapping `ErrUserNotFound` → 404, `ErrChannelNotFound` → 404, `ErrInvalidExpiry` → 400, duplikat → 409; response 201 dengan subscription lengkap (`source=admin_assign`).
- [ ] **B4 — Handler revoke**: `DELETE /channels/:id/subscriptions?user_id=` hanya menandai `revoked_at` pada subscription aktif; sudah tidak aktif → 404/409 sesuai keputusan; tidak menghapus baris; response 200/204. Endpoint `revoke` sudah dipanggil dari router dengan path `/channels/:id/subscriptions` dan method DELETE; parameter `user_id` perlu dipastikan dibaca (bukan diabaikan).
- [ ] **B5 — List subscription admin**: `GET /channels/:id/subscriptions` menampilkan `user_id` (admin), `starts_at`, `expires_at`, dan status aktif/kedaluwarsa/cabut dihitung dari waktu (keputusan 6); termanifestasi `revoked_at` untuk audit.
- [ ] **B6 — Redeem konsisten**: pastikan `Redeem` juga mematuhi aturan "satu aktif per (user, channel)" dan mengembalikan error yang jelas (sudah ada `ErrSubscriptionAlreadyActive`); tidak ada perubahan kalau sudah konsisten.
- [ ] **B7 — Manual check subscription** (oleh `user`): assign dengan masa depan → 201; assign masa lalu/format salah → 400; assign duplikat → 409; revoke → subscription tidak aktif; member melihat subscription miliknya; member tidak bisa assign orang lain (403/404).

### Fase C — MT5 & strategy untuk mengikuti signal

- [ ] **C1 — Ikatan strategy–channel**: (a) kolom `channel_id` di `strategies` + unique, atau (b) tabel relasi — pilih dan tulis keputusannya. Aturan: strategy hanya diikat ke channel yang user punya subscription aktif; satu strategy hanya satu channel; strategy tetap bila subscription dibatalkan (keputusan 7).
- [ ] **C2 — Migration (jika (a))**: `000007`/`000008` tambah kolom/index; `down.sql`; pertahankan data existing (`channel_id NULL`).
- [ ] **C3 — Service strategy**: validasi ownership (`account_id` milik user via token), channel exist & user berlangganan aktif, batas unik per akun/channel; input strategy (name, symbols, lot, TP/SL, direction) sudah ada di `strategy_service` — integrasikan validasi channel tanpa mengganti logika existing.
- [ ] **C4 — Handler/DTO & response**: tambahkan `channel_id` di request/response strategy bila dipakai; mapping error 400/403/404/409; dokumentasikan di Swagger (`docs/swagger.*` + `docs/docs.go`) lewat `make swagger` (atau catat perlu regenerasi).
- [ ] **C5 — Manual check MT5/strategy** (oleh `user`): buat akun MT5 + strategy; ikat ke channel dengan subscription aktif → sukses; ikat ke channel tanpa subscription / milik user lain → gagal; subscription kedaluwarsa → strategi tetap ada (keputusan 7) dan member tidak lagi dianggap subscribe; hapus subscription → strategi tetap; lihat dari sisi member.

### Fase D — Penutup

- [ ] **D1 — Regenerate Swagger** bila ada perubahan DTO/route (mis. `expires_at` wajib, DTO assign); pastikan `docs/swagger.json`, `docs/swagger.yaml`, `docs/docs.go` konsisten. Kalau tidak ada perubahan DTO/route, lewati.
- [ ] **D2 — Build/vet**: `go build ./...`, `go vet ./...`; `go test ./...` hanya bila cepat/berguna (jangan test berulang).
- [ ] **D3 — Ringkasan verifikasi**: daftar endpoint yang diuji oleh `user`, status yang diharapkan, dan keputusan open yang masih menunggu konfirmasi.

---

## 7. Pertanyaan Masih Terbuka (kecil, tidak memblokir Fase A/B)

1. Channel non-aktif (`is_active = false`): assign baru ditolak, atau member yang sudah berlangganan tetap dapat signal? Saat ini keputusan belum diambil.
2. Kebijakan FK saat hard delete channel (keputusan 4): `ON DELETE CASCADE` (subscription & strategy ikut terhapus) atau `RESTRICT` (delete ditolak bila ada subscription/strategi)? Pilih saat menyusun migration A2/C2.
3. Apakah `GET /channels/:id/subscriptions` hanya untuk admin (sudah begitu di router)? Kalau member perlu melihat anggota channel, perlu keputusan terpisah.

---

## 8. File Terkait (scan terbatas, di dalam direktori project)

- `internal/channel/handler/channel_handler.go`, `internal/channel/service/channel_service.go`, `internal/channel/repository/postgres_channel_repository.go`, `internal/channel/model/channel.go`
- `internal/subscription/handler/subscription_handler.go`, `internal/subscription/service/subscription_service.go`, `internal/subscription/model/subscription.go`
- `internal/metatrader5/model/strategy.go`, `internal/metatrader5/service/strategy_service.go`, `internal/metatrader5/handler/strategy_handler.go`
- `internal/http/router.go` (route & middleware role), `internal/bootstrap/bootstrap.go` (wiring)
- `internal/migrations/000003_create_channels.*`, `000004_create_strategies.*`, `000005_add_direction_to_strategy_symbols.*`
- `docs/002-plan-crud-strategy.md`, `docs/003-plan-server-created.md` (pola & keputusan existing)

Aturan tetap: scan hanya dalam direktori project ini, tidak scan pola keluar, jangan commit, test dilakukan `user`.