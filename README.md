# CBT Sekolah API — 100% Golang (`backend-test`)

Migrasi penuh dari `api-cbt-main` (Express + Prisma) ke **100% Golang** dengan fokus performa tinggi, konsumsi RAM rendah, dan keamanan JWT + Argon2id.

## Stack & Optimasi Performa
- **Router:** `chi/v5` (zero-allocation routing, timeout, recoverer, rate-limiter).
- **ORM:** `GORM` dengan `PrepareStmt: true` & `SkipDefaultTransaction: true`.
- **Database:** Mendukung **PostgreSQL** (`DATABASE_URL`) atau **SQLite WAL Mode** (`DB_PATH`) secara otomatis.
- **Auth & Keamanan:** `Argon2id` (pure Go) + `JWT HS256`.
- **Cache:** In-memory TTL cache (`sync.RWMutex`) untuk broadcast, peringatan pengawas, dan rotasi token.

### Cara Menjalankan di WSL

```bash
cd /mnt/c/Users/ACER/Documents/backend-test
go run .
```

Atau build binary produksi:

```bash
go build -ldflags="-s -w" -o bin/cbt-server .
./bin/cbt-server
```

## Deploy ke Vercel (Serverless API)
1. Siapkan `api/index.go` dan `vercel.json` (sudah tersedia).
2. Set Environment Variables di dashboard Vercel:
   - `DATABASE_URL` — Connection string PostgreSQL (misalnya Neon PostgreSQL)
   - `JWT_SECRET` — Secret key JWT produksi
   - `SEED_ON_START` — `true` (untuk inisialisasi awal) atau `false`
3. Deploy dengan `vercel --prod` atau hubungkan repository Git ke Vercel.

## Akun Seed Default (`SEED_ON_START=true`)
- **Admin:** `admin` / `admin123`
- **Guru:** `guru` / `guru123`
- **Siswa:** `siswa1` / `siswa123`
- **Token Ujian Aktif:** `PAN-2026`

## Endpoint Utama
- `GET /api/health` — Status DB, goroutine, dan penggunaan RAM
- `POST /api/auth/login`, `POST /api/auth/student-enter`, `GET /api/auth/me`
- `GET/POST/PUT/DELETE /api/bank-soal` & `/api/bank-soal/{id}/soal`
- `GET/POST/PATCH/DELETE /api/ujian` & `/api/ujian/classes`
- `POST /api/exam/start`, `PUT /api/exam/answer`, `PUT /api/exam/answers/batch`, `POST /api/exam/violation`, `POST /api/exam/submit`
- `GET/POST /api/proctoring/...`
- `GET /api/nilai/...`
- `GET/POST/DELETE /api/siswa/...`
