...existing code...
# go-final-task — Final Task

Ringkasan  
Proyek backend Go kecil menggunakan Fiber + GORM + MySQL. Menyediakan autentikasi (register & login) dan resource lain (lihat folder `handlers` / `routes` untuk daftar endpoint).

Persyaratan
- Go 1.20+ terinstal
- MySQL berjalan
- Git (opsional)
- Postman / curl untuk testing

Persiapan (singkat)
1. Clone atau salin folder proyek ke mesinmu.
2. Masuk ke folder proyek:
   ```powershell
   cd d:\Code\Project\go-final-task
   ```
3. Install dependency dan rapikan modul:
   ```powershell
   go mod tidy
   ```

Konfigurasi environment  
Proyek sekarang membaca konfigurasi secara hardcoded di `database/database.go`. Agar mudah dijalankan, buat database MySQL sesuai nama yang digunakan (default di proyek):
- Nama database default: `go_final_task`
- User: `root` (atau sesuaikan DSN di file `database/database.go`)

Contoh membuat database (MySQL):
```sql
CREATE DATABASE go_final_task CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci;
```

(Jika mau: disarankan mengganti hardcoded DSN di `database/database.go` menjadi membaca dari env var: DB_USER, DB_PASS, DB_HOST, DB_PORT, DB_NAME, dan menambahkan JWT_SECRET di env.)

Menjalankan server
```powershell
# dari folder proyek
go run main.go
# atau build lalu jalankan
go build -o app .
.\app.exe
```
Perhatikan output di terminal untuk port yang dipakai (default biasanya :8080, cek `main.go`).

Endpoints penting (yang ada sekarang)
- Register (membuat user + otomatis membuat toko)
  - Method: POST
  - URL: http://localhost:8080/register  (sesuaikan path jika berbeda di `routes`)
  - Headers:
    - Content-Type: application/json
  - Body JSON:
    ```json
    {
      "nama": "Budi",
      "email": "budi@example.com",
      "no_telp": "08123456789",
      "kata_sandi": "rahasia123"
    }
    ```
  - Response sukses: status 200/201 dengan objek `user` dan `toko`.

- Login (mengembalikan JWT token)
  - Method: POST
  - URL: http://localhost:8080/login (port bisa disesuaikan)
  - Headers:
    - Content-Type: application/json
  - Body JSON:
    ```json
    {
      "email": "budi@example.com",
      "kata_sandi": "rahasia123"
    }
    ```
  - Response sukses: JSON berisi `data.token` (gunakan sebagai `Authorization: Bearer <token>` untuk endpoint yang butuh auth).

Contoh curl untuk testing
- Register:
  ```bash
  curl -X POST http://localhost:8080/register \
    -H "Content-Type: application/json" \
    -d '{"nama":"Budi","email":"budi@example.com","no_telp":"08123456789","kata_sandi":"rahasia123"}'
  ```
- Login:
  ```bash
  curl -X POST http://localhost:8080/login \
    -H "Content-Type: application/json" \
    -d '{"email":"budi@example.com","kata_sandi":"rahasia123"}'
  ```

Menyiapkan Postman
1. Pastikan server berjalan dan dapat diakses (http://localhost:PORT).
2. Buat request baru dengan method & URL sesuai di atas.
3. Set header `Content-Type: application/json`.
4. Pilih Body -> raw -> JSON dan masukkan contoh JSON.
5. Klik Send. Jika register sukses, cek tabel `users` dan `tokos` di DB.

Menemukan semua endpoint di project
Dari PowerShell (di folder proyek):
```powershell
Select-String -Path .\**\*.go -Pattern "app.Get(", "app.Post(", "app.Put(", "app.Delete(", ".Group(" -List
```
Atau buka file `routes` / `main.go` untuk daftar rute lengkap dan middleware (auth/CORS).

Troubleshooting umum
- 400 Invalid request body / Unprocessable Entity
  - Pastikan header `Content-Type: application/json`.
  - Pastikan JSON valid dan key sesuai `json` tags di struct model.
- Connection refused
  - Periksa server sudah jalan dan port benar.
- Error "Email already exists" atau "Phone number already exists"
  - Gunakan email/no_telp yang unik.

Rekomendasi sebelum submit
- Ubah hardcoded credential ke environment variables (untuk keamanan).
- Tambahkan file `.env.example` dengan variabel yang dibutuhkan.
- Jalankan `go mod tidy` dan pastikan `go.sum` ada.
- Tambahkan README ini ke root repo, commit, dan push ke GitHub.

Contoh .env.example (opsional)
```
DB_USER=root
DB_PASS=
DB_HOST=127.0.0.1
DB_PORT=3306
DB_NAME=go_final_task
PORT=8080
JWT_SECRET=your_jwt_secret_here
```

License
- Tambahkan LICENSE jika diperlukan (mis. MIT) sebelum upload.
