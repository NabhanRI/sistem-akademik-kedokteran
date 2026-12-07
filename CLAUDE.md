# CLAUDE.md

Instruksi untuk Claude Code di repo ini. Baca sampai habis sebelum mengerjakan apa pun.

## Konteks project

Sistem Akademik Program Studi Kedokteran UDINUS: tes kemampuan programmer, deadline Senin 7 Desember 2026 24.00 WIB (target aman 23.30).

Sebelum mengerjakan task, **baca `docs/PRD.md` dan `docs/PLAN.md`**. Kode seperti F-01, KRS-03, A-07, K-04 merujuk ke PRD.

Target: Level 1 + Level 2 selesai dengan rapi. Level 3 dan Level 4 opsional (karena keterbatasan waktu): hanya dikerjakan jika lolos checkpoint L2 di PLAN (L2 selesai dan dites manual paling lambat 19.00).

## Stack

- Backend: Go 1.22+, Gin, GORM (driver postgres), golang-migrate (file `.sql`), golang-jwt v5, bcrypt, testify
- Frontend: Vite + React + TypeScript, React Router, TanStack Query, axios, React Hook Form + Zod, Tailwind CSS
- Database: PostgreSQL 16
- Infrastruktur: Docker Compose (`db`, `backend`, `frontend`)

## Struktur

```
backend/
  cmd/api/main.go
  internal/{config,database,model,dto,repository,service,handler,middleware,apperror}
  migrations/            # 000001_nama.up.sql / .down.sql
  seed/
frontend/src/
  api/ components/ features/{auth,mahasiswa,blok,krs}/ routes/ types/
docs/
```

## Cara kerja (wajib diikuti)

1. **Satu task dalam satu waktu.** Kerjakan hanya task yang diminta. Jangan menyentuh file di luar task.
2. **Buat plan dulu, jangan langsung menulis kode.** Plan berisi:
    - Tujuan task dan kode PRD yang terkait
    - Daftar file yang akan **ditambah** dan **diubah**
    - Langkah implementasi
    - Cara verifikasi (test apa, perintah apa)
    - Pertanyaan atau ambiguitas, ditulis **di dalam plan**
3. **Tunggu persetujuan.** Jangan mengeksekusi apa pun sebelum saya review dan menyetujui plan.
4. **Jelaskan dengan bahasa sederhana.** Saya baru belajar Go. Setiap kode Go yang ditulis harus disertai penjelasan singkat: apa fungsinya, kenapa ditulis begitu, dan sintaks Go yang mungkin baru. Saya harus bisa menjelaskan semua kode ke penilai.
5. **Setelah selesai:** jalankan verifikasi, laporkan hasilnya apa adanya (termasuk yang gagal), lalu usulkan pesan commit.

## Aturan kode

### Backend

- Struktur berlapis: **handler** (HTTP saja) → **service** (aturan bisnis) → **repository** (query DB saja). Handler tidak boleh memanggil GORM langsung.
- `context.Context` diteruskan dari handler sampai repository (`db.WithContext(ctx)`).
- **Jangan menelan error.** Setiap error dikembalikan atau di-log, lalu dipetakan ke status HTTP lewat `internal/apperror`.
- Jangan memakai `AutoMigrate`. Semua perubahan skema lewat file migration baru (jangan mengedit migration lama yang sudah di-commit).
- Operasi multi-tabel memakai transaksi: `db.WithContext(ctx).Transaction(func(tx *gorm.DB) error { ... })`.
- Jangan menyusun SQL dengan menggabungkan string input user. Pakai parameter GORM.
- Aturan bisnis ditulis sebagai fungsi murni di `service/` agar bisa di-unit-test tanpa DB.
- Format error JSON: `{"error": {"code", "message", "fields"}}` (lihat PRD › Rancangan API).
- Otorisasi selalu dicek di backend.

### Frontend

- Kelompokkan per fitur di `features/`.
- Data fetching lewat TanStack Query. Setiap halaman daftar punya loading, error, dan empty state.
- Validasi form di klien tidak menggantikan validasi server: tampilkan pesan error per field dari backend.

### Keamanan dan data

- Tidak ada secret di repo. Pakai `.env` (di-ignore) dan perbarui `.env.example` jika menambah variabel.
- Data dummy saja. Jangan memakai data mahasiswa asli.

## Git

- Branch per fitur sesuai PLAN (`feat/l1-mahasiswa`, `feat/l2-krs`, ...). Jangan commit langsung ke `main`.
- Pesan commit: `tipe(scope): deskripsi` dengan tipe `feat|fix|test|docs|chore|refactor`.
- Tambahkan `(AI-assisted)` di akhir pesan jika commit sebagian besar ditulis AI.
- Jangan push, merge, reset, atau menghapus branch tanpa perintah saya.

## AI usage log

Setelah setiap task, ingatkan saya untuk mengisi `docs/AI-USAGE-LOG.md`, dan usulkan satu entri (tugas, prompt, hasil AI, verifikasi, koreksi). Tulis apa adanya, termasuk kesalahan yang ditemukan.