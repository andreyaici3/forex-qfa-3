Pada plan ini kita akan handle sebuah request 

Path: api/v1/metatrader/accounts
Method: POST
Payload:
{
  "account_type": "demo",
  "broker": "string",
  "expires_at": "string",
  "login": "string",
  "name": "string",
  "password": "string",
  "server": "string"
}

Untuk saat ini expires_at ini masih mandatory dan plannya adalah hilangkan key ini, sehingga nanti untuk expires_at diisi langsung oleh server saat create dengan nilai null. 

Aturan
- File yang harus kamu scan hanya dalam directori project ini dan tidak boleh keluar
- Jangan terlalu banyak melakukan test, biarkan saya yang langsung menguji
- jangan melakukan commit apapun
- jangan scan pola keluar

List File yang bersangkutan
- ./internal/metatrader5/handler/account_handler.go
- ./internal/metatrader5/model/account.go
- ./internal/metatrader5/repository/postgres_account_repository.go
- ./internal/metatrader5/service/account_service.go
- ./internal/migrations/000002_create_metatrader_accounts.up.sql
- ./internal/migrations/000002_create_metatrader_accounts.down.sql

## Hasil pemahaman code

`expires_at` saat ini mandatory di 4 layer:
- Handler: `CreateAccountRequest.ExpiresAt` dan `UpdateAccountRequest.ExpiresAt` pakai `binding:"required"`, lalu di-`time.Parse` RFC3339 (error 400 kalau invalid).
- Model: `Account.ExpiresAt` bertipe `time.Time` (non-pointer, tidak bisa NULL di JSON).
- Service: `CreateAccountInput.ExpiresAt` dan `UpdateAccountInput.ExpiresAt` bertipe `time.Time`, divalidasi `validateExpiry` (`ErrExpiryRequired` kalau zero, `ErrExpiryInPast` kalau bukan masa depan).
- Repository: `Create` dan `Update` selalu mengirim `account.ExpiresAt` ke kolom `expires_at`; `scanAccount` scan ke `time.Time` non-pointer (gagal kalau DB NULL).
- DB: kolom `expires_at TIMESTAMPTZ NOT NULL` di migration `000002`.

Target: `expires_at` dihapus dari payload create, diisi server dengan `null` saat create. Pada update, nilai `expires_at` yang existing dipertahankan (tidak di-overwrite). Output JSON `expires_at` menjadi `null`.

## Task

### Task 1 - Migration: buat kolom `expires_at` nullable [x]
- Edit `internal/migrations/000002_create_metatrader_accounts.up.sql`: ubah `expires_at TIMESTAMPTZ NOT NULL` menjadi `expires_at TIMESTAMPTZ` (nullable).
- Pastikan `down.sql` tetap konsisten.
- Catatan: kalau DB sudah terlanjur jalan, perlu `ALTER TABLE metatrader_accounts ALTER COLUMN expires_at DROP NOT NULL` (cukup jalankan via SQL manual, tidak ada migration runner baru).

### Task 2 - Model: `ExpiresAt` menjadi pointer [x]
- `internal/metatrader5/model/account.go`: ubah `ExpiresAt time.Time` menjadi `ExpiresAt *time.Time` dengan tag `json:"expires_at"`. Nilai nil akan serialisasi jadi `null`.

### Task 3 - Service: input & validasi expiry [x]
- `CreateAccountInput`: ubah `ExpiresAt time.Time` menjadi `*time.Time` (atau hapus field; server selalu set `nil`).
- `Create`: hapus pemanggilan `validateExpiry`, set `ExpiresAt: nil` di struct `model.Account`.
- `UpdateAccountInput`: hapus field `ExpiresAt` (update tidak mengubah expiry).
- `Update`: hapus pemanggilan `validateExpiry` dan baris `account.ExpiresAt = input.ExpiresAt.UTC()` — biarkan nilai existing di `account` dipertahankan.
- Hapus fungsi `validateExpiry`, error `ErrExpiryRequired`, `ErrExpiryInPast` (atau biarkan jika masih dipakai tempat lain — cek references di project).

### Task 4 - Handler: hapus `expires_at` dari request [x]
- `CreateAccountRequest`: hapus field `ExpiresAt`.
- `UpdateAccountRequest`: hapus field `ExpiresAt`.
- `Create`: hapus blok `time.Parse` untuk `req.ExpiresAt`, hapus field `ExpiresAt` di `service.CreateAccountInput`.
- `Update`: hapus blok `time.Parse` untuk `req.ExpiresAt`, hapus field `ExpiresAt` di `service.UpdateAccountInput`.
- `handleAccountError`: hapus mapping `ErrExpiryRequired` dan `ErrExpiryInPast`.
- Hapus import `time` jika tidak lagi terpakai.

### Task 5 - Repository: handling NULL pada scan & insert/update [x]
- Tugas tambahan yang terselesaikan: test `TestCreateAccountRejectsInvalidExpiry` di [account_handler_test.go](internal/metatrader5/handler/account_handler_test.go) diubah menjadi `TestCreateAccountWithoutExpiry` (201 tanpa `expires_at`), karena field payload sudah tidak ada lagi.
- `scanAccount`: scan `expires_at` ke variabel nullable (`*time.Time` atau `pgtype.Timestamptz`), assign ke `account.ExpiresAt` (nil jika NULL).
- `Create`: kirim `account.ExpiresAt` (nil → NULL di DB). Pastikan driver menerima pointer.
- `Update`: tetap kirim `account.ExpiresAt` existing (nil → NULL) agar tidak error.
- Update `accountColumns` tidak perlu diubah (kolom sama).

### Task 6 - Verifikasi manual (oleh user) [x]
- `go build ./...` dan `go test ./...` pass, `go vet` bersih.
- Swagger docs (`docs/swagger.json`, `docs/swagger.yaml`, `docs/docs.go`) diregenerasi lewat `make swagger`/`swag init`; `CreateAccountRequest`/`UpdateAccountRequest` tidak lagi memuat `expires_at`.
- Manual oleh user: `POST` tanpa `expires_at` → 201, response `expires_at: null`, DB NULL; `PUT` tanpa `expires_at` → nilai existing tetap; `GET`/`LIST` tidak error.
- Jalankan build (`go build ./...`) dan pastikan tidak ada error kompilasi.
- Uji `POST api/v1/metatrader/accounts` tanpa `expires_at` di payload → 201, response `expires_at: null`, DB kolom `expires_at` NULL.
- Uji `PUT` tanpa `expires_at` → nilai existing tetap.
- Uji `GET`/`LIST` → `expires_at: null` tidak error.
- Pastikan tidak ada test otomatis tambahan (user yang menguji langsung).

### Task 7 - Hapus key `user_id` dari beberapa response api [x]
- Alasan: `user_id` cuma milik owner (auth), tidak perlu di-expose client; ID account sudah cukup untuk identifikasi.
- **Catatan keputusan (user)**: `user_id` tetap tersimpan & dipakai di DB/keamanan (query tetap filter by `user_id`), hanya **tidak ditampilkan di response**. Jadi jangan dihapus dari DB/query/scan.
- `model.Account`: field `UserID` dipertahankan, tapi ganti tag jadi `json:"-"` → tidak muncul di JSON response (POST/GET/PUT/LIST), tapi masih ada di struct untuk layer internal.
- `postgres_account_repository.go`: tidak berubah — `user_id` tetap di `accountColumns`, di INSERT, dan `scanAccount` (scan ke `account.UserID`).
- Service tidak berubah — `Create` masih set `account.UserID`.
- Update `List`/`Get`/`Update` response: `user_id` otomatis hilang karena tag struct-nya sama.
- Verifikasi: `go build ./...`, `go test ./...`, regenerate swagger; `model.Account` di swagger tidak punya `user_id`, tapi query DB tetap memakai `user_id`.
- Catatan: ini perubahan contract API (client yang sudah memakai `user_id` akan kehilangan key). Konfirmasi ke frontend sebelum deploy.

### Task 8 - Periksa kembali semua query wajib menggunakan user_id [x]
- User ID ini wajib ada setiap query guna menghindari orang mengedit akun yang bukan milik dirinya 
- User ID yang dipakai untuk query berdasarkan user yang sedang login, bukan dari parameter yang didapat dari request 
- Meskipun user id ini ada dan dipakai untuk query, namun ketika menampilkan data ke API key ini tidak perlu di expose
- Hasil audit query di `postgres_account_repository.go`:
  - `Create`: `user_id` dikembalikan sebagai param INSERT `$1` (sebelumnya sempat hilang sehingga kolom/param tidak sinkron); nilai dari `account.UserID` yang di-set service dari `userID` auth middleware.
  - `FindByID`: `WHERE user_id = $1 AND id = $2`.
  - `FindAllByUserID`: `WHERE user_id = $1`.
  - `Update`: `WHERE id = $8 AND user_id = $9` (dikembalikan; sebelumnya sempat hilang).
  - `Delete`: `WHERE id = $1 AND user_id = $2`.
  - `scanAccount`: `user_id` di-scan ke `account.UserID` (bukan variabel dummy).
  - Handler: semua method (`Create`, `List`, `Get`, `Update`, `Delete`) ambil `userID` dari `authMiddleware.GetUserIdentity(c)` (auth token), bukan parameter request.
  - Model: `UserID` tag `json:"-"` sehingga tidak ikut response API.
