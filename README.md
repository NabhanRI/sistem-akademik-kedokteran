# Sistem Akademik Prodi Kedokteran

Aplikasi pengelolaan data akademik program studi kedokteran berbasis blok: mahasiswa, dosen, blok beserta komponen penilaiannya, prasyarat, dan dosen pengampu. Dibuat untuk tes kemampuan programmer.

Status pengerjaan: **Level 1 selesai** (CRUD backend dan frontend). Level 2 (login dan KRS) belum dikerjakan; lihat [Batasan](#batasan-dan-rencana-pengembangan).

## Stack

| Bagian | Teknologi |
| --- | --- |
| Backend | Go, Gin, GORM, golang-migrate (file `.sql`), testify |
| Frontend | Vite, React, TypeScript, React Router, TanStack Query, axios, React Hook Form + Zod, Tailwind CSS |
| Database | PostgreSQL 16 |
| Infrastruktur | Docker Compose (`db`, `backend`, `frontend`), nginx |

## Menjalankan

Kebutuhan: Docker dan Docker Compose.

```bash
cp .env.example .env
docker compose up --build
```

| Layanan | Alamat |
| --- | --- |
| Frontend | http://localhost:5173 |
| Backend API | http://localhost:8080/api/v1 |
| Health check | http://localhost:8080/api/v1/health |
| PostgreSQL | `localhost:5433` (user, password, dan nama DB ada di `.env`) |

Saat start, backend menjalankan migration lalu mengisi data dummy (`SEED_DATA=true`) jika database masih kosong. Semua nilai di `.env.example` adalah nilai dummy untuk development.

Untuk menghapus data dan mulai dari awal: `docker compose down -v`, lalu `docker compose up --build`.

### Development tanpa Docker untuk backend/frontend

```bash
# database saja
docker compose up -d db

# backend: memuat variabel dari .env ke shell dulu (bash), DB_HOST=localhost, DB_PORT=5433
cd backend && set -a && source ../.env && set +a && go run ./cmd/api

# frontend (proxy /api ke localhost:8080)
cd frontend && npm install && npm run dev
```

### Test

```bash
cd backend && go test ./...
cd frontend && npm run build && npm run lint
```

Backend memiliki unit test untuk aturan validasi dan bisnis (fungsi murni di `service/`), parsing pagination dan filter, config, serta middleware error. Frontend belum memiliki test otomatis; type-check dijalankan lewat `npm run build`.

## Fitur

**Backend (API)**
- CRUD Mahasiswa, Dosen, dan Blok dengan pencarian `q`, filter, dan pagination (`page`, `page_size`, maks. 100).
- Blok disimpan bersama komponen penilaian, prasyarat, dan dosen pengampu dalam satu transaksi. `PUT` mengganti seluruh relasi.
- Total bobot komponen harus 100, jenis komponen tidak boleh dobel, blok tidak boleh menjadi prasyarat dirinya sendiri, id prasyarat/dosen harus ada (422, kode `F-02`).
- Default komponen: `wajib = true`, nilai minimum 60, OSCE 70.
- Data yang sudah dipakai KRS, atau blok yang masih menjadi prasyarat blok lain, tidak bisa dihapus (409).

**Frontend**
- Halaman daftar Mahasiswa dan Blok: cari (debounce 300 ms), filter, pagination, hapus dengan dialog konfirmasi.
- Loading, error, dan empty state di setiap halaman daftar.
- Form tambah/ubah dengan validasi klien dan pesan error per field dari backend.
- Form blok dengan baris komponen dinamis dan bilah total bobot yang diperbarui langsung.
- Dosen hanya tersedia lewat API (dipakai sebagai pilihan dosen pengampu di form blok).

## API

Semua endpoint di bawah prefix `/api/v1`.

| Method | Endpoint | Keterangan |
| --- | --- | --- |
| GET | `/health` | 200 jika DB terhubung, 503 jika tidak |
| GET | `/mahasiswa?page=&page_size=&q=&status=&angkatan=` | Daftar `{data, meta}` |
| POST | `/mahasiswa` | 201 |
| GET, PUT, DELETE | `/mahasiswa/:id` | 200 / 200 / 204 |
| GET | `/dosen?page=&page_size=&q=` | Daftar `{data, meta}` |
| POST | `/dosen` | 201 |
| GET, PUT, DELETE | `/dosen/:id` | 200 / 200 / 204 |
| GET | `/blok?page=&page_size=&q=&semester=` | Daftar `{data, meta}` |
| POST | `/blok` | 201, detail + komponen, prasyarat, dosen |
| GET, PUT, DELETE | `/blok/:id` | 200 / 200 / 204 |

Format error seragam:

```json
{ "error": { "code": "VALIDATION_ERROR", "message": "Input tidak valid", "fields": { "nim": "wajib diisi" } } }
```

| Status | Arti |
| --- | --- |
| 400 | Format input salah (`VALIDATION_ERROR`, `BAD_REQUEST`) |
| 404 | Data atau endpoint tidak ditemukan |
| 409 | Duplikat (NIM, NIDN, email, kode blok) atau data masih dipakai |
| 422 | Lolos format, tetapi melanggar aturan bisnis (kode aturan PRD, mis. `F-02`) |
| 500 | Kesalahan server (detail hanya di log) |

## Data seed

Semua data buatan (email berdomain `.test`).

- 3 periode akademik (2 lampau, 1 aktif), 3 dosen, 15 mahasiswa.
- 9 blok (B1.1 sampai B3.5, masing-masing 6 SKS) dengan komponen penilaian bertotal bobot 100. Rantai prasyarat: B1.1 → B1.2 → B2.1/B2.2, dan B2.1 → B3.1.
- Beberapa KRS untuk skenario uji aturan KRS (Level 2).

## Struktur

```
backend/
  cmd/api/            # entry point
  internal/
    config/ database/ # konfigurasi .env, koneksi DB, migration, seed
    model/ dto/       # bentuk data DB dan bentuk data API
    repository/       # query DB saja
    service/          # aturan bisnis (fungsi murni, di-unit-test)
    handler/          # HTTP saja + router
    middleware/ apperror/
  migrations/         # 000001_init_schema.up/down.sql
  seed/
frontend/src/
  api/ components/ hooks/ types/
  features/mahasiswa/ features/blok/
docs/                 # PRD, PLAN, ERD, AI usage log
```

Alur backend: **handler → service → repository**. `context.Context` diteruskan sampai ke query.

## Dokumentasi

- [docs/ERD.md](docs/ERD.md): diagram relasi tabel dan aturan yang dijaga database.
- [docs/PRD.md](docs/PRD.md): kebutuhan, asumsi (A-xx), dan keputusan (K-xx).
- [docs/PLAN.md](docs/PLAN.md): rencana kerja per fase.
- [docs/AI-USAGE-LOG.md](docs/AI-USAGE-LOG.md): log penggunaan AI selama pengerjaan.

## Keputusan desain

- **Format NIM `A12.YYYY.NNNNN`** mengikuti soal. Prefix disimpan sebagai konstanta `KodeProdi`, sehingga mudah diganti jika prodi memakai kode lain (misalnya K11).
- **Hard delete.** Mahasiswa yang keluar cukup ditandai lewat `status` (`lulus`, `dropout`), sedangkan data yang sudah memiliki KRS dilindungi FK `ON DELETE RESTRICT`.
- **Validasi berlapis.** Format dicek di service (400), aturan bisnis di service (422), dan keunikan serta relasi tetap dijaga database sebagai pengaman terakhir.
- **Proxy `/api` lewat Vite dan nginx**, sehingga frontend dan API berada di origin yang sama dan backend tidak perlu konfigurasi CORS.

## Batasan dan rencana pengembangan

- **Login dan otorisasi per role belum ada** (Level 2). Tabel `users` dan `refresh_tokens` sudah disiapkan di skema. Rencana: login dengan email (F-08), dan ke depan login dengan NIM/NIDN.
- **KRS** (pengambilan blok, cek prasyarat, batas 24 SKS) belum dikerjakan; data seed untuk skenario ujinya sudah tersedia.
- **Prasyarat melingkar** (A → B → A) belum dicek; yang dicegah baru prasyarat ke diri sendiri.
- `PUT /blok/:id` menghapus lalu menyisipkan ulang komponen penilaian. Perlu ditinjau ulang jika nanti ada nilai mahasiswa yang merujuk ke komponen.
- Pilihan prasyarat dan dosen di form blok mengambil maksimum 100 data.
- Frontend belum memiliki test otomatis.
