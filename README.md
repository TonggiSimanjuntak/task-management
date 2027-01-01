# Task Management

Aplikasi sederhana untuk mengelola task: login, melihat daftar task, menambah, mengubah, menghapus, dan mengubah status task, serta memilih assignee dari daftar user.

Dibuat sebagai technical test Fullstack Developer Intern di PT Moonlay Technologies.

## Teknologi

| Bagian | Teknologi |
|---|---|
| Frontend | Next.js 16 (React, JavaScript, App Router) |
| Backend | Go + Gin |
| Database | PostgreSQL 16 |
| Autentikasi | JWT (HS256), password disimpan dengan bcrypt |

## Fitur

- Login dengan akun yang sudah ada di database (seed)
- Halaman daftar task hanya bisa dibuka setelah login
- Tambah, ubah, dan hapus task
- Ubah status task langsung dari daftar (Todo, In Progress, Done)
- Dropdown assignee diambil dari API (`GET /api/users`)
- Validasi input di backend (judul wajib, deadline wajib, assignee harus ada)

## Tampilan

Halaman login

![Halaman login](docs/screenshots/Screenshot%202027-01-01%20135417.png)

Halaman daftar task

![Halaman daftar task](docs/screenshots/Screenshot%202027-01-01%20135454.png)

Form tambah task

![Form tambah task](docs/screenshots/Screenshot%202027-01-01%20135555.png)

## Struktur Folder

```
task-management/
├── backend/
│   ├── cmd/api/main.go          # titik masuk aplikasi
│   ├── database/
│   │   ├── schema.sql           # membuat tabel
│   │   └── seed.sql             # data contoh
│   ├── internal/
│   │   ├── handlers/            # menerima request dan mengirim response
│   │   ├── services/            # aturan bisnis dan validasi
│   │   ├── repositories/        # query SQL
│   │   ├── models/              # bentuk data
│   │   ├── middlewares/         # cek token JWT
│   │   ├── helpers/             # format response
│   │   └── router/              # daftar endpoint
│   └── .env.example
├── frontend/
│   ├── app/
│   │   ├── login/page.js        # halaman login
│   │   ├── tasks/page.js        # halaman daftar task
│   │   ├── layout.js
│   │   └── globals.css
│   ├── components/              # LoginForm, TasksHeader, TaskForm, TaskCard
│   └── lib/api.js               # pemanggil API + token
└── docs/
    ├── erd.png
    └── TASK-MANAGEMENT.postman_collection.json
```

## Yang Perlu Disiapkan

- Go **1.26.10** atau lebih baru
- Node.js **20.9** atau lebih baru
- PostgreSQL **16**

## Cara Menjalankan

### 1. Clone repository

```bash
git clone https://github.com/TonggiSimanjuntak/task-management.git
cd task-management
```

### 2. Siapkan database

Masuk ke PostgreSQL sebagai `postgres`:

```bash
psql -U postgres
```

Buat user aplikasi dan database (ganti `password_kamu` dengan password sendiri):

```sql
CREATE ROLE task_app WITH LOGIN PASSWORD 'password_kamu';
CREATE DATABASE task_management;
\c task_management
GRANT USAGE ON SCHEMA public TO task_app;
ALTER DEFAULT PRIVILEGES FOR ROLE postgres IN SCHEMA public
  GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO task_app;
\q
```

Jalankan schema dan data contoh dari folder `backend/database`:

```bash
cd backend/database
psql -U postgres -d task_management -f schema.sql -f seed.sql
cd ../..
```

Perintah yang sama bisa dijalankan lagi kapan saja untuk mengembalikan data contoh.

### 3. Jalankan backend

```bash
cd backend
cp .env.example .env
```

Di Command Prompt Windows, gunakan `copy .env.example .env`, atau salin file `.env.example` secara manual lalu ubah namanya menjadi `.env`.

Isi file `.env`:

| Variabel | Keterangan |
|---|---|
| `PORT` | Port backend, contoh `8080` |
| `DATABASE_URL` | Ganti `ISI_PASSWORD_DI_SINI` dengan password `task_app` |
| `JWT_SECRET` | Teks acak yang panjang |
| `FRONTEND_URL` | Alamat frontend, contoh `http://localhost:3000` (untuk CORS) |

Lalu jalankan:

```bash
go run ./cmd/api
```

Backend berjalan di `http://localhost:8080`. Cek dengan membuka `http://localhost:8080/api/health`.

### 4. Jalankan frontend

Buka terminal baru:

```bash
cd frontend
npm install
```

Buat file `frontend/.env.local`:

```
NEXT_PUBLIC_API_URL=http://localhost:8080
```

Lalu jalankan:

```bash
npm run dev
```

Buka `http://localhost:3000`.

## Akun Demo

Semua akun memakai password `password123`.

| Nama | Username |
|---|---|
| Tonggi Simanjuntak | `tonggi` |
| Andro Silitonga | `andro` |
| Ucok Tampubolon | `ucok` |

## Endpoint API

Semua endpoint diawali `/api`. Endpoint bertanda ✅ membutuhkan header `Authorization: Bearer <token>`.

| Method | Endpoint | Token | Keterangan |
|---|---|---|---|
| GET | `/api/health` | | Cek backend dan database |
| POST | `/api/auth/login` | | Login, mengembalikan token JWT |
| GET | `/api/auth/me` | ✅ | Data user yang sedang login |
| GET | `/api/users` | ✅ | Daftar user (untuk dropdown assignee) |
| GET | `/api/tasks` | ✅ | Daftar task |
| GET | `/api/tasks/:id` | ✅ | Detail task |
| POST | `/api/tasks` | ✅ | Tambah task |
| PUT | `/api/tasks/:id` | ✅ | Ubah task |
| PATCH | `/api/tasks/:id/status` | ✅ | Ubah status task |
| DELETE | `/api/tasks/:id` | ✅ | Hapus task |

Semua response memakai format yang sama:

```json
{
  "success": true,
  "message": "Daftar task berhasil diambil",
  "data": []
}
```

## Dokumentasi

- **ERD**: `docs/erd.png`
- **Postman**: import `docs/TASK-MANAGEMENT.postman_collection.json` ke Postman. Jalankan request **login benar** lebih dulu; token akan tersimpan otomatis ke variabel collection dan dipakai oleh request lain. Setiap request sudah punya contoh request dan response.

## Catatan Teknis

- Backend dibagi menjadi tiga lapisan: **handler** (menerima request dan mengirim response), **service** (aturan bisnis dan validasi), dan **repository** (query SQL).
- Password user disimpan dalam bentuk hash **bcrypt**, bukan teks asli.
- Login menghasilkan token **JWT** yang berlaku 24 jam. Token disimpan di `localStorage` dan dikirim lewat header `Authorization`. Karena JWT tidak disimpan di server, logout cukup dengan menghapus token di browser.
- Aplikasi terhubung ke database memakai user `task_app` yang hanya punya hak SELECT, INSERT, UPDATE, dan DELETE.
- Di frontend, halaman menyimpan data dan logika, sedangkan tampilan dipisah ke folder `components`.

## Keterbatasan

- Belum ada refresh token. Token yang sudah keluar tetap berlaku sampai kedaluwarsa.
- Daftar task belum memiliki fitur pencarian, filter, atau pagination.
- Belum ada unit test.

## Bonus Chatbot

Bonus chatbot belum dikerjakan pada test ini karena keterbatasan waktu. Namun, saya yakin dapat menambahkan fitur tersebut bila diberi kesempatan. Sebagai gambaran, berikut pengalaman saya yang berkaitan:

- **[Jaga](https://github.com/TonggiSimanjuntak/jaga)**: chatbot berbasis Gemini dengan *function calling*. Chatbot memanggil fungsi backend (Go) untuk mengecek data di database, memandu kuis risiko, dan mengirim laporan, lalu menjawab berdasarkan hasil fungsi tersebut, bukan dari ingatan model.
- **[llm-hallucination](https://github.com/TonggiSimanjuntak/llm-hallucination)**: proyek tim (saya sebagai ketua) yang mengukur halusinasi LLM pada pertanyaan layanan publik berbahasa Indonesia. Dengan RAG, tingkat halusinasi turun dari 84,1% menjadi 4,8% pada 63 soal uji.

Kalau chatbot ditambahkan ke aplikasi ini, rencananya chatbot menjawab pertanyaan tentang task (misalnya "task apa yang deadline-nya minggu ini?") dengan mengambil data dari API task terlebih dahulu, supaya jawabannya sesuai data dan tidak mengarang.

## Pembuat

**Tonggi Simanjuntak**

- Email: tonggisim28@gmail.com
- GitHub: [TonggiSimanjuntak](https://github.com/TonggiSimanjuntak)
- LinkedIn: [Tonggi Simanjuntak](https://www.linkedin.com/in/tonggi-simanjuntak-371a0b398)
