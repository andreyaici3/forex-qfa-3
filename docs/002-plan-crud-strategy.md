# Plan CRUD Strategy

## Tujuan

Membuat fitur CRUD **Strategy** untuk trading dengan MetaTrader 5 account. Setiap strategy dimiliki oleh satu MetaTrader account (parent) milik user yang sedang login. Di dalam strategy terdapat konfigurasi per simbol yang diikuti.

## Aturan Strategi

1. **Parent**: Strategy wajib terhubung ke `metatrader_accounts.id`. **Tabel strategy tidak punya kolom `user_id`** — kepemilikan diwarisi dari parent account (`metatrader_accounts.user_id`). Karena itu semua query strategi harus melewati parent account dengan filter `user_id` dari auth, bukan ID dari request.
2. **Daftar simbol yang bisa diikuti** (batas maksimum/penyaring awal, tapi value-nya custom dari user):
   - `XAUUSD`
   - `XAUUSCALP`
   - `NASDAQ`
   - `NQ100`
- `symbol` **bukan enum/tipe kepanjangan di kode**: nilainya dari user (mis. `XAUUSDc`, `NAS100`). Yang tetap batasan:
  - `symbol` wajib, string, maks ~20 karakter, tidak boleh kosong/dup dalam satu strategy.
  - `symbol` **tidak boleh mengandung spasi** (internal maupun di awal/akhir; bisa trim dulu lalu di-reject kalau masih ada spasi).
  - Tidak ada whitelist hard-coded di kode; validasi hanya format/ukuran.
3. **Mapping per simbol**: setiap simbol yang dipilih/dicentang pada strategy punya baris konfigurasi sendiri:
   - `broker_symbol` (string): nama simbol di broker, mis. `XAUUSDc`, `NAS100`.
   - `enabled` (bool): toggle on/off. Jika `false`, signal untuk simbol ini di-skip.
   - `lot` (numeric > 0): ukuran lot, mis. `0.01` untuk XAUUSDc, `0.05` untuk NASDAQ.
4. **Take Profit (TP)** — nullable (boleh `null` = tanpa TP):
   - `tp_mode` + `tp_value` (keduanya harus ada atau keduanya kosong):
     - `pips`: `tp_value` > 0, mis. `300`.
     - `percentage`: `tp_value` > 0, mis. `0.1` berarti 0.1% dari entry.
     - `index_tp`: `tp_value` berupa bilangan bulat >= 1 (urutan index TP, 1, 2, dst).
   - Contoh: `tp_mode = "pips", tp_value = 300`.
5. **Stop Loss (SL)** — nullable (boleh `null` = tanpa SL):
   - `sl_mode` + `sl_value` (keduanya harus ada atau keduanya kosong):
     - `pips`: `sl_value` > 0.
     - `percentage`: `sl_value` > 0, mis. `0.1` berarti 0.1% dari entry.
   - `index_tp` **tidak berlaku** untuk SL.

## Asumsi & Keputusan Desain

- Strategy punya `name` (string, wajib) dan `description` (opsional) agar bisa dibedakan antar strategy.
- Unique: satu strategy tidak boleh punya dua baris untuk simbol canonical yang sama (`strategy_id`, `symbol`).
- Strategy dan konfigurasi simbolnya dibuat/diperbarui dalam satu transaksi DB (atomik).
- Hapus strategy → hapus semua baris simbolnya (`ON DELETE CASCADE`).
- Hapus MetaTrader account → strategy dan baris simbolnya ikut terhapus (`ON DELETE CASCADE`).
- `user_id` **tidak** ada di tabel `strategies`/`strategy_symbols`; ambil dari join ke parent account.
- Endpoint diusulkan (nested di account, sesuai pola `authMiddleware.Authenticate()`):
  - `POST   /api/v1/metatrader/accounts/:id/strategies` (param `:id` = account id; Gin butuh nama param sama dengan route `/accounts/:id`)
  - `GET    /api/v1/metatrader/accounts/:id/strategies` (param `:id` = account id)
  - `GET    /api/v1/metatrader/strategies/:id`
  - `PUT    /api/v1/metatrader/strategies/:id`
  - `DELETE /api/v1/metatrader/strategies/:id`
- `user_id` tidak ada di tabel maupun di response (tidak perlu di-expose; kepemilikan lewat parent account).
- Validasi ownership dilakukan berdasarkan `user_id` dari token auth, bukan dari payload.

## Aturan Coding

- File yang harus kamu scan hanya dalam direktori project ini dan tidak boleh keluar.
- Jangan terlalu banyak melakukan test, biarkan user yang langsung menguji.
- Jangan melakukan commit apapun.
- Jangan scan pola keluar.
- Kerjakan hanya pada task yang sedang berjalan saja, untuk pembatasan context.

## File Terkait (existing)

- `internal/metatrader5/model/account.go` — pola model & tag JSON.
- `internal/metatrader5/repository/account_repository.go` dan `postgres_account_repository.go` — pola repo.
- `internal/metatrader5/handler/account_handler.go` — pola handler + error mapping.
- `internal/http/router.go` — registrasi route + middleware.
- `internal/bootstrap/bootstrap.go` — wiring dependency.
- `internal/migrations/` — migration berurutan (terakhir `000003_create_channels`).

## Task

### Task 1 - Model & tipe enum [x]
- Buat `internal/metatrader5/model/strategy.go`:
  - `TPMode` (enum string): `pips`, `percentage`, `index_tp`.
  - `SLMode` (enum string): `pips`, `percentage`.
  - `Symbol`: string biasa (bukan enum/tipe kepanjangan), validasi format di service.
  - Struct `Strategy`: `ID`, `AccountID`, `Name`, `Description`, `Symbols []StrategySymbol`, `CreatedAt`, `UpdatedAt`.
  - Struct `StrategySymbol`: `ID`, `StrategyID`, `Symbol`, `BrokerSymbol`, `Enabled`, `Lot`, `TPMode *TPMode`, `TPValue *float64`, `SLMode *SLMode`, `SLValue *float64`.
- Tentukan tipe `Lot`/`TPValue`/`SLValue` (mis. `float64` / `*float64`) dan pastikan `index_tp` tetap validasi integer di service.

### Task 2 - Migration [x]
- Buat `internal/migrations/000004_create_strategies.up.sql` dan `.down.sql`.
- Tabel `strategies`:
  - `id UUID PRIMARY KEY DEFAULT gen_random_uuid()`
  - `account_id UUID NOT NULL` (FK ke `metatrader_accounts(id)` ON DELETE CASCADE) — satu-satunya sumber kepemilikan.
  - `name VARCHAR(100) NOT NULL`, `description TEXT NULL`.
  - Index `(account_id)`; jangan punya index `user_id` di tabel ini.
  - `created_at`, `updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()`.
  - Index `(account_id)`.
- Tabel `strategy_symbols`:
  - `id UUID PRIMARY KEY DEFAULT gen_random_uuid()`
  - `strategy_id UUID NOT NULL` (FK ke `strategies(id)` ON DELETE CASCADE).
  - `symbol VARCHAR(20) NOT NULL` (bukan CHECK enum; hanya ukuran/NOT NULL).
  - `broker_symbol VARCHAR(50) NOT NULL`.
  - `enabled BOOLEAN NOT NULL DEFAULT TRUE`.
  - `lot NUMERIC(18,4) NOT NULL` (CHECK > 0).
  - `tp_mode VARCHAR(20) NULL` (CHECK in `pips`,`percentage`,`index_tp`), `tp_value NUMERIC(18,4) NULL`.
  - `sl_mode VARCHAR(20) NULL` (CHECK in `pips`,`percentage`), `sl_value NUMERIC(18,4) NULL`.
  - `created_at`, `updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()`.
  - UNIQUE `(strategy_id, symbol)`.
  - CHECK: `tp_mode`/`tp_value` harus sama-sama NULL atau sama-sama NOT NULL; `sl_mode`/`sl_value` juga; nilai value > 0.
- `.down.sql`: `DROP TABLE IF EXISTS strategy_symbols; DROP TABLE IF EXISTS strategies;`.
- Pastikan embed migration (`internal/migrations/embed.go`) otomatis memuat file baru (cek pola glob).

### Task 3 - Repository interface & implementasi Postgres [x]
- Buat `internal/metatrader5/repository/strategy_repository.go` (interface `StrategyRepository`) dengan method:
  - `Create(ctx, userID, strategy *model.Strategy) error` — insert strategy + semua symbol dalam satu transaksi, dengan guard `SELECT ... FROM metatrader_accounts WHERE id = accountID AND user_id = userID`.
  - `FindByID(ctx, userID, id) (*model.Strategy, error)` — load symbols dengan join ke `metatrader_accounts` filter `user_id`; tidak ada filter `user_id` langsung di tabel.
  - `FindAllByAccountID(ctx, userID, accountID) ([]*model.Strategy, error)` — filter parent account milik `userID` (JOIN `metatrader_accounts`), bukan `user_id` di tabel strategy.
  - `Update(ctx, userID, strategy *model.Strategy) error` — update strategy + replace symbols dalam satu transaksi, dengan validasi pemilik lewat join `metatrader_accounts` (`userID`).
  - `Delete(ctx, userID, id) (bool, error)` — hapus strategi yang parent account-nya milik `userID` (join, bukan kolom `user_id`).
- Implementasi `internal/metatrader5/repository/postgres_strategy_repository.go` mengikuti pola `postgres_account_repository.go` (pgx, scan pointer untuk kolom nullable).
- Pastikan semua query `SELECT/UPDATE/DELETE` memuat `user_id` dari parameter/auth.

### Task 4 - Service & validasi [x]
- Buat `internal/metatrader5/service/strategy_service.go`:
  - Input structs: `CreateStrategyInput`, `UpdateStrategyInput` (name, description, symbols).
  - Validasi:
    - `name` wajib, maks 100 karakter.
    - `symbols` minimal 1; tiap `symbol` string wajib (maks 20, bukan enum/whitelist, tidak boleh ada spasi setelah trim); tidak boleh duplikat value `symbol` dalam satu strategy.
    - `broker_symbol` wajib, maks 50 karakter.
    - `lot` > 0.
    - TP: jika mode ada → value wajib > 0; jika `index_tp` → nilai harus bilangan bulat >= 1; jika mode nil → value harus nil.
    - SL: mode hanya `pips`/`percentage`; jika mode ada → value wajib > 0; konsisten null/non-null.
  - Error sentinel untuk tiap aturan validasi (pola sama seperti `account_service.go`), plus `ErrStrategyNotFound`.
  - Kepemilikan: validasi parent account sebelum create/update (`FindByID(ctx, userID, accountID)` di account repo) — jika tidak ada → `ErrAccountNotFound`. Tidak ada field `user_id` di input model strategy; kepemilikan selalu lewat `userID` dari auth + `accountID`.
  - `Create` menerima `accountID` dari path (bukan dari body); `userID` dari auth token.
- Inject `AccountRepository` ke `StrategyService` untuk validasi parent account.

### Task 5 - Handler & request/response DTO [x]
- Buat `internal/metatrader5/handler/strategy_handler.go`:
  - `CreateStrategyRequest`, `UpdateStrategyRequest` dengan JSON:
    - `name`, `description`, `symbols` (`[]` berisi `symbol`, `broker_symbol`, `enabled`, `lot`, `tp_mode`, `tp_value`, `sl_mode`, `sl_value`).
  - Gunakan `binding` secukupnya; validasi domain tetap di service.
  - Method handler: `Create`, `List`, `Get`, `Update`, `Delete` (pola sama `account_handler.go`: ambil `userID` dari `currentUserID(c)`, parse UUID path, logging, `response.Success`/`BadRequest`/`Conflict`/`NotFound`).
  - Error mapping di `handleStrategyError` untuk semua sentinel error (termasuk `ErrAccountNotFound` → 404/bad request sesuai konteks).
  - Response memakai `model.Strategy` (tidak ada `user_id` di model/tabel, jadi tidak bisa muncul).

### Task 6 - Router & bootstrap wiring [x]
- `internal/http/router.go`:
  - Tambahkan `strategyHandler` ke `Router` dan `NewRouter`.
  - Daftarkan route di bawah group yang memakai `authMiddleware.Authenticate()`:
    - `/api/v1/metatrader/accounts/:id/strategies` (POST, GET; `:id` = account id, konsisten dengan route account yang sudah ada)
    - `/api/v1/metatrader/strategies/:id` (GET, PUT, DELETE)
- `internal/bootstrap/bootstrap.go`:
  - Buat `strategyRepository`, `strategyService` (inject accountRepository), `strategyHandler`, dan pass ke router.
- Cek tidak ada import cycle.

### Task 7 - Swagger & verifikasi manual [x]
- Tambahkan anotasi godoc swag di handler (pola sama `account_handler.go`).
- Jalankan `swag init -g cmd/api/main.go --parseInternal -o docs` untuk regenerate `docs/docs.go`, `docs/swagger.json`, `docs/swagger.yaml`.
- Verifikasi build: `go build ./...` dan `go vet ./...`.
- Uji manual oleh user:
  - POST strategy dengan beberapa simbol, mapping broker, TP/SL berbagai mode, dan TP/SL null.
  - GET list/get hanya menampilkan strategy yang parent account-nya milik user yang login; strategy account user lain tidak bisa diakses (404).
  - PUT update simbol/TP/SL; DELETE strategy; pastikan simbol ikut terhapus.
  - Verifikasi di DB: tabel `strategies`/`strategy_symbols` tidak punya kolom `user_id`.
  - Pastikan response tidak memuat `user_id`.


## Fitur Yang Masih Kurang

### Fitur 1 - Tambah satu simbol ke strategy yang sudah ada

Masalah: saat ini untuk menambah satu simbol, client harus memanggil `PUT /api/v1/metatrader/strategies/:id` dengan seluruh daftar `symbols` (update replace-all). Tidak ada endpoint untuk menambah satu simbol saja.

Keputusan desain:
- Endpoint baru: `POST /api/v1/metatrader/strategies/:id/symbols`.
- Request body: satu `StrategySymbolRequest` (field sama dengan item di `symbols` saat create).
- Response `201` dengan data `model.StrategySymbol`.
- Ownership: strategy harus milik user login (cek parent account via join `metatrader_accounts.user_id`).
- Duplikat `symbol` dalam strategy yang sama (case exact, sesuai unique index DB) → `409 Conflict` dengan error sentinel baru `ErrStrategySymbolAlreadyExists`.
- Insert atomik dalam satu query/repo call.

#### Task 8 - Repository: method `AddSymbol` [x]
- `internal/metatrader5/repository/strategy_repository.go`: tambah `AddSymbol(ctx context.Context, userID uuid.UUID, strategyID uuid.UUID, symbol *model.StrategySymbol) error`.
- `internal/metatrader5/repository/postgres_strategy_repository.go`: implement `AddSymbol`:
  - `INSERT INTO strategy_symbols (...) SELECT ... FROM strategies s JOIN metatrader_accounts a ON a.id = s.account_id WHERE s.id = $1 AND a.user_id = $2 RETURNING id` (guard ownership).
  - Map error unique violation `strategy_symbols_strategy_symbol_unique` ke error sentinel repo (atau kembalikan error yang bisa dideteksi service via `isDuplicateStrategySymbol`).
  - Jika tidak ada row (strategy bukan milik user / tidak ada) → kembalikan `pgx.ErrNoRows`.

#### Task 9 - Service: method `AddSymbol` + validasi [x]
- `internal/metatrader5/service/strategy_service.go`:
  - Tambah `ErrStrategySymbolAlreadyExists = errors.New("strategy symbol already exists")`.
  - Method `AddSymbol(ctx, userID, strategyID, input StrategySymbolInput) (*model.StrategySymbol, error)`:
    - Cek strategy milik user lewat repo `FindByID(ctx, userID, strategyID)` → `ErrStrategyNotFound` jika nil.
    - Validasi single symbol dengan `buildStrategySymbol` (reuse validasi symbol/broker/lot/TP/SL; duplicate map kosong).
    - Set `StrategyID = strategyID`; panggil repo `AddSymbol`.
    - `pgx.ErrNoRows` → `ErrStrategyNotFound`; duplicate constraint → `ErrStrategySymbolAlreadyExists`.
    - Return symbol dengan ID terisi.

#### Task 10 - Handler, route, swagger [x]
- `internal/metatrader5/handler/strategy_handler.go`:
  - Tambah method `AddSymbol` + interface `StrategyUseCase.AddSymbol`.
  - Parse `id` strategy, bind `StrategySymbolRequest` (bukan array), panggil service, response `201` `"MetaTrader strategy symbol added successfully"`.
  - Map `ErrStrategySymbolAlreadyExists` → `409 Conflict` di `handleStrategyError`.
  - Anotasi swag: `@Router /api/v1/metatrader/strategies/{id}/symbols [post]`.
- `internal/http/router.go`: daftarkan `strategies.POST("/:id/symbols", r.strategyHandler.AddSymbol)` di group `strategies` (sudah pakai `Authenticate()`).
- Regenerate swagger: `swag init -g cmd/api/main.go --parseInternal -o docs`.
- Verifikasi `go build ./...` dan `go vet ./...`.

### Fitur 2 - Direction per simbol: LONG / SHORT / BOTH

Aturan:
- Setiap `StrategySymbol` punya `direction` enum: `long`, `short`, `both`.
- Arti: `long` = hanya ikut signal long, skip short; `short` = hanya ikut signal short, skip long; `both` = ikut keduanya.
- Default untuk data lama / request tanpa `direction`: `both` (backward compatible).
- Nilai di luar enum → validasi 400.
- Field disimpan di tabel `strategy_symbols`, di-response JSON sebagai `direction`, dan ikut di semua insert/update/read simbol.

#### Task 11 - Model: enum + field `Direction` [x]
- `internal/metatrader5/model/strategy.go`:
  - Tambah `type Direction string` dengan konstanta `DirectionLong = "long"`, `DirectionShort = "short"`, `DirectionBoth = "both"`.
  - Tambah field `Direction Direction` dengan tag `json:"direction"` di `StrategySymbol`.

#### Task 12 - Migration: kolom `direction` [x]
- Buat `internal/migrations/000005_add_direction_to_strategy_symbols.up.sql` dan `.down.sql` (jangan ubah `000004` yang sudah jalan).
- `.up.sql`: `ALTER TABLE strategy_symbols ADD COLUMN direction VARCHAR(10) NOT NULL DEFAULT 'both';` + CHECK `direction IN ('long','short','both')` (nama constraint `strategy_symbols_direction_check`).
- `.down.sql`: `ALTER TABLE strategy_symbols DROP CONSTRAINT IF EXISTS strategy_symbols_direction_check; ALTER TABLE strategy_symbols DROP COLUMN IF EXISTS direction;`.
- Update jumlah file di `internal/migrations/embed_test.go` (8 → 10).

#### Task 13 - Repository: persist & scan `direction` [x]
- `internal/metatrader5/repository/postgres_strategy_repository.go`:
  - `strategySymbolColumns`: tambah `direction`.
  - `insertStrategySymbols`: insert kolom + value `direction`.
  - `scanStrategySymbol`: scan `direction` ke `symbol.Direction`.
  - `AddSymbol` (Task 8) juga menyertakan `direction`.

#### Task 14 - Service: input, default, validasi direction [x]
- `internal/metatrader5/service/strategy_service.go`:
  - `StrategySymbolInput`: tambah `Direction *string` (atau string; putuskan dan konsisten dengan handler).
  - Tambah `ErrStrategyDirectionInvalid = errors.New("direction must be either long, short, or both")`.
  - Validasi: kosong/nil → default `model.DirectionBoth`; value selain `long`/`short`/`both` → `ErrStrategyDirectionInvalid`.
  - `buildStrategySymbol` set `Direction` hasil validasi.

#### Task 15 - Handler, DTO, swagger, verifikasi [x]
- `StrategySymbolRequest`: tambah `Direction *string json:"direction"`; konversi ke input service.
- `handleStrategyError`: map `ErrStrategyDirectionInvalid` → 400.
- `handleStrategyError`: map `ErrStrategySymbolAlreadyExists` → 409.
- Regenerate swagger (`swag init -g cmd/api/main.go --parseInternal -o docs`) dan pastikan `direction` muncul di schema request/response.
- Verifikasi `go build ./...` dan `go vet ./...`.
- Uji manual user: create/update strategy dengan masing-masing direction, arah invalid → 400, data lama terbaca `both`, POST symbol baru mengembalikan direction sesuai input/default.

### Fitur 3 - Hapus satu simbol dari strategy

Masalah: belum ada endpoint untuk menghapus satu simbol tertentu dari strategy; update replace-all tidak praktis.

Keputusan desain:
- Endpoint baru: `DELETE /api/v1/metatrader/strategies/:id/symbols/:symbol_id`.
- Delete hard-delete satu baris `strategy_symbols` yang cocok `id = :symbol_id` dan `strategy_id = :id`.
- Ownership dicek lewat strategy → parent account (`metatrader_accounts.user_id` dari auth); bukan lewat payload.
- Simbol tidak ditemukan atau strategy bukan milik user → `404 Not Found` dengan error sentinel `ErrStrategySymbolNotFound` / `ErrStrategyNotFound`.
- Strategy wajib tetap punya minimal 1 simbol (aturan create/update: `symbols` minimal 1). Hapus simbol terakhir ditolak → `409 Conflict` dengan sentinel `ErrStrategyLastSymbol`.
- Response `200` envelope sukses (`data: null`), pola sama DELETE strategy.

#### Task 16 - Repository: method `DeleteSymbol` [x]
- `internal/metatrader5/repository/strategy_repository.go`: tambah `DeleteSymbol(ctx context.Context, userID uuid.UUID, strategyID uuid.UUID, symbolID uuid.UUID) (bool, error)`.
- `internal/metatrader5/repository/postgres_strategy_repository.go`: implement `DeleteSymbol`:
  ```sql
  DELETE FROM strategy_symbols ss
  USING strategies s
  JOIN metatrader_accounts a ON a.id = s.account_id
  WHERE ss.id = $1
    AND ss.strategy_id = $2
    AND s.id = ss.strategy_id
    AND a.user_id = $3
  ```
  Return `tag.RowsAffected() > 0, nil`; error dibungkus `fmt.Errorf("delete strategy symbol: %w", err)`.

#### Task 17 - Service: method `DeleteSymbol` + validasi [x]
- `internal/metatrader5/service/strategy_service.go`:
  - Tambah sentinel `ErrStrategySymbolNotFound = errors.New("strategy symbol not found")` dan `ErrStrategyLastSymbol = errors.New("strategy must have at least one symbol")`.
  - Method `DeleteSymbol(ctx, userID, strategyID, symbolID) error`:
    - `FindByID(ctx, userID, strategyID)` → nil → `ErrStrategyNotFound`.
    - Cari `symbolID` di `strategy.Symbols`; tidak ada → `ErrStrategySymbolNotFound`.
    - Jika `len(strategy.Symbols) <= 1` → `ErrStrategyLastSymbol`.
    - Panggil repo `DeleteSymbol`; `deleted == false` → `ErrStrategySymbolNotFound`.
    - Return error wrapped seperti method delete lain.

#### Task 18 - Handler, route, swagger [x]
- `internal/metatrader5/handler/strategy_handler.go`:
  - Tambah `DeleteSymbol` ke interface `StrategyUseCase` + handler method.
  - Parse `:id` (strategy) dan `:symbol_id` (`parseStrategySymbolID`, 400 jika UUID invalid).
  - Panggil service; log `"metatrader strategy symbol deleted"` dengan `strategy_id` dan `symbol_id`.
  - Response `200` `"MetaTrader strategy symbol deleted successfully"` (`data: null`).
  - `handleStrategyError`: `ErrStrategySymbolNotFound` → 404; `ErrStrategyLastSymbol` → 409.
  - Anotasi swag: `@Router /api/v1/metatrader/strategies/{id}/symbols/{symbol_id} [delete]`.
- `internal/http/router.go`: daftarkan `strategies.DELETE("/:id/symbols/:symbol_id", r.strategyHandler.DeleteSymbol)` di group `strategies` (auth middleware sudah terpasang).
- Regenerate swagger: `swag init -g cmd/api/main.go --parseInternal -o docs`.
- Verifikasi `go build ./...` dan `go vet ./...`.
- Uji manual user: hapus simbol -> 200 dan hilang dari GET; hapus simbol yang sudah tidak ada -> 404; hapus simbol terakhir -> 409; strategy/user lain -> 404.