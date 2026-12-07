# PLAN — Rencana Eksekusi Sistem Akademik FK UDINUS

Dibuat: Minggu, 6 Desember 2026, 15.00 WIB · Direvisi: Senin, 7 Desember 2026, 13.30 WIB
Deadline: **Senin, 7 Desember 2026, 24.00 WIB** · Target aman (semua PR merge, link terkirim): **23.30 WIB**
Acuan: `docs/PRD.md` (kode F-xx, KRS-xx, A-xx, K-xx merujuk ke sana)

## Prinsip kerja

- **Target:** L1 + L2 selesai dan rapi. L3 dan L4 opsional: hanya dikerjakan jika lolos checkpoint L2 (lihat Revisi jadwal).
- **Pembagian kerja:** Claude Code membuat plan dan memberi kode beserta penjelasan di chat; saya mereview lalu menuliskan sendiri semua kode. Claude Code hanya boleh menjalankan pengecekan read-only (build, test, logs, SELECT, curl GET) dan menyiapkan pesan commit. Perintah yang mengubah state (commit, push, `docker compose up/restart/down`, migration, seed, perubahan data DB) saya jalankan sendiri, atau Claude Code minta izin dulu.
- **Satu task, satu sesi Claude Code.** Claude Code membuat plan → saya review → baru dieksekusi. Tidak menyentuh file di luar task.
- **Setiap task selesai = test/cek manual lulus + commit.** Setiap fase selesai = PR ke `main`.
- **Mahasiswa dikerjakan pertama dan paling teliti.** Polanya (handler → service → repository, validasi, pagination, error) jadi template untuk Blok dan Dosen.
- **AI-USAGE-LOG diisi setiap selesai task**, minimal 1 baris. Jangan ditunda ke akhir.
- **Commit setiap 30–60 menit.** Format `tipe(scope): deskripsi`, tambah `(AI-assisted)` bila dibantu AI.

## Revisi jadwal (Senin 13.30)

Fase 1 molor dari rencana (seharusnya selesai Minggu 17.45), karena kode Fase 1 saya tulis sendiri sambil belajar sintaks Go. Deadline ternyata Senin **24.00**, bukan 17.30. Jadwal sisa disusun ulang: backend L1 + L2 dikerjakan dulu (aturan KRS punya bobot nilai terbesar), baru frontend. Target aman 23.30. Jika terlambat, potong sesuai "Urutan pemotongan" di bawah.

| Waktu | Fase | Branch | Hasil |
| --- | --- | --- | --- |
| Sen 13.30–14.15 | 1. Fondasi backend: task 3 seed + apperror | `chore/project-setup` | Data dummy, format error seragam, **PR → main** |
| Sen 14.15–15.15 | 2. CRUD Mahasiswa | `feat/l1-mahasiswa` | Template pola berlapis |
| Sen 15.15–16.15 | 3. CRUD Blok + Dosen | `feat/l1-blok-dosen` | Transaksi, bobot 100 |
| Sen 16.15–16.45 | Makan | | |
| Sen 16.45–17.45 | 5. Auth backend | `feat/l2-auth` | JWT, role, kepemilikan data |
| Sen 17.45–19.15 | 6. KRS + unit test | `feat/l2-krs` | KRS-01..05, ≥ 8 test |
| Sen 19.15–20.30 | 4. Frontend L1 | `feat/l1-frontend` | Halaman Mahasiswa + Blok, **L1 selesai** |
| Sen 20.30–21.00 | Makan | | |
| Sen 21.00–22.00 | 7. Frontend L2 | `feat/l2-frontend` | Login, guard, halaman KRS, **L2 selesai** |
| Sen 22.00–23.00 | 8. Dokumentasi | `docs/final` | README, ARSITEKTUR, ERD, API, AI log |
| Sen 23.00–23.30 | 9. Uji clean clone + **Freeze** | `main` | Semua PR merge, repo public, link terkirim |
| Sen 23.30–24.00 | Buffer darurat | | Hanya perbaikan kritis |
| Sen 24.00 | Deadline | | Tidak ada commit lagi |

**Checkpoint L2 (pengganti checkpoint L3 lama):**

- **Syarat lolos:** Fase 1–7 sudah merge ke `main` (L1 + L2 termasuk frontend), `go test ./...` hijau, dan tes manual lulus: login dengan 3 akun demo, menu sesuai role, KRS diterima dan ditolak sesuai KRS-01..05 dari browser.
- **Lolos dan masih tersisa ≥ 3 jam sebelum 22.00** (artinya checkpoint lolos paling lambat 19.00) → lanjut ke level berikutnya: L3 backend dulu (F-14, F-15, F-16, F-19), di branch `feat/l3-penilaian`.
- **Tidak lolos atau waktu < 3 jam** → L3 dan L4 dilewati, alasannya ditulis di README.
- **Apa pun hasilnya,** Fase 8 dokumentasi mulai paling lambat 22.00, dan freeze 23.00–23.30.

Waktu di judul tiap fase di bawah adalah jadwal awal dan dibiarkan sebagai catatan.

## Jadwal awal (Minggu 15.00, sudah tidak berlaku)

| Waktu | Fase | Branch | Hasil |
| --- | --- | --- | --- |
| Min 15.00–15.45 | 0. Setup | `main` | Tools siap, repo + kerangka + docs |
| Min 15.45–17.45 | 1. Fondasi backend | `chore/project-setup` | Gin jalan di Docker, migration + seed |
| Min 17.45–18.30 | Istirahat | | |
| Min 18.30–20.30 | 2. CRUD Mahasiswa | `feat/l1-mahasiswa` | Template pola berlapis |
| Min 20.30–21.00 | Makan | | |
| Min 21.00–23.00 | 3. CRUD Blok + Dosen | `feat/l1-blok-dosen` | Transaksi, bobot 100 |
| Min 23.00–00.30 | 4a. Frontend L1 (Mahasiswa) | `feat/l1-frontend` | Vite + halaman Mahasiswa |
| 00.30–06.30 | **Tidur** | | |
| Sen 06.30–07.30 | 4b. Frontend L1 (Blok) | `feat/l1-frontend` | L1 selesai, PR |
| Sen 07.30–09.30 | 5. Auth backend | `feat/l2-auth` | JWT, role, kepemilikan data |
| Sen 09.30–11.30 | 6. KRS + unit test | `feat/l2-krs` | KRS-01..05, ≥ 8 test |
| Sen 11.30–12.00 | Makan + **checkpoint L3** | | Putuskan L3 atau tidak |
| Sen 12.00–13.30 | 7. Frontend L2 | `feat/l2-frontend` | Login, guard, halaman KRS |
| Sen 13.30–15.00 | 8. Dokumentasi | `docs/final` | README, ARSITEKTUR, ERD, API, AI log |
| Sen 15.00–16.30 | 9. Buffer / L3 | `feat/l3-penilaian` | Uji clean clone; L3 jika sempat |
| Sen 16.30–17.00 | **Freeze** + kirim link | `main` | Repo public, link terkirim |
| Sen 17.30 | Deadline | | Tidak ada commit lagi |

## Fase 0 — Setup (Min 15.00–15.45)

- [x] Cek tools: `go version` (≥ 1.22), `docker --version` + `docker compose version`, `node -v` (≥ 20), `git --version`. Install yang belum ada.
- [x] Buat repo GitHub **public** `sistem-akademik-kedokteran`, clone ke lokal.
- [x] Buat folder `backend/`, `frontend/`, `docs/`.
- [x] Tambah `.gitignore` (`.env`, `node_modules/`, `dist/`, binary Go), `.env.example`, `README.md` (judul saja dulu).
- [x] Masukkan `docs/PRD.md`, `docs/PLAN.md`, `docs/AI-USAGE-LOG.md` (kerangka + entri pertama: diskusi PRD), `CLAUDE.md`.
- [x] Commit: `chore: inisialisasi repo, PRD, dan rencana kerja`, push ke `main`.

**Selesai jika:** repo public berisi kerangka + docs, semua tools jalan.

## Fase 1 — Fondasi backend (Min 15.45–17.45)

- [x] `go mod init`, install Gin, GORM, driver postgres, golang-migrate, validator, testify.
- [x] `internal/config`: baca env ke struct `Config`.
- [x] `internal/database`: koneksi GORM + jalankan migration saat start.
- [x] `migrations/000001_init_schema.up/down.sql`: tabel L1–L2 (users, mahasiswa, dosen, blok, komponen_penilaian, blok_prasyarat, blok_dosen, periode_akademik, krs, refresh_tokens) lengkap dengan FK, CHECK, unique, indeks.
- [x] `seed/`: 3 dosen, 15 mahasiswa (status campuran), 9 blok dengan komponen + prasyarat, 3 periode (1 aktif), 9 KRS skenario uji KRS-01..05. Akun login (termasuk admin) dipindah ke Fase 5.
- [x] `internal/apperror` + middleware error: format error JSON seragam (PRD › Rancangan API).
- [x] `GET /api/v1/health`.
- [x] `backend/Dockerfile` + `docker-compose.yml` (service `db` + `backend`, healthcheck DB).

**Selesai jika:** `docker compose up` → `curl localhost:8080/api/v1/health` = 200, tabel dan seed ada di DB. **PR → main.**

## Fase 2 — CRUD Mahasiswa (Min 18.30–20.30) · F-01, F-04, F-05

- [x] `model/mahasiswa.go`, `dto/mahasiswa.go` (request + validasi: format NIM, email, status, angkatan).
- [x] `repository/mahasiswa_repository.go`: Create, FindByID, List (pagination + `q` + filter status/angkatan), Update, Delete. Semua menerima `ctx`.
- [x] `service/mahasiswa_service.go`: cek NIM/email duplikat → 409; tolak hapus jika sudah punya KRS → 409 (A-13).
- [x] `handler/mahasiswa_handler.go` + daftar route.
- [x] Unit test validasi NIM (valid, tahun salah, digit kurang).
- [x] Uji manual: semua endpoint dengan curl/Postman, termasuk kasus 400, 404, 409, 422.

**Selesai jika:** semua endpoint Mahasiswa jalan dengan status code benar. **PR → main.**

## Fase 3 — CRUD Blok + Dosen (Min 21.00–23.00) · F-02, F-03

- [ ] Blok + komponen penilaian: simpan/ubah dalam **satu transaksi**; validasi total bobot = 100, jenis tidak dobel, nilai minimum default (60, OSCE 70).
- [ ] Prasyarat (tidak boleh diri sendiri) dan dosen pengampu di request Blok.
- [ ] Filter blok per semester, pencarian kode/nama.
- [ ] CRUD Dosen (mengikuti template Mahasiswa).
- [ ] Unit test validasi bobot (tepat 100, kurang, lebih, jenis dobel).

**Selesai jika:** blok dengan komponen tersimpan utuh atau gagal utuh. **PR → main.**

## Fase 4 — Frontend L1 (Min 23.00–00.30, Sen 06.30–07.30) · F-07

- [ ] `npm create vite@latest frontend -- --template react-ts`, install React Router, TanStack Query, axios, React Hook Form, Zod, Tailwind.
- [ ] `src/api/client.ts` (axios), `components/` umum: Table, Pagination, LoadingState, ErrorState, EmptyState, ConfirmDialog.
- [ ] `features/mahasiswa/`: halaman daftar (cari, filter, pagination) + form tambah/ubah + hapus.
- [ ] `features/blok/`: halaman daftar + form dengan komponen dinamis (tambah/hapus baris, total bobot tampil langsung).
- [ ] Tampilkan pesan error per field dari backend di form.
- [ ] `frontend/Dockerfile` + tambahkan ke `docker-compose.yml`.

**Selesai jika:** `docker compose up` menjalankan ketiga service, CRUD Mahasiswa dan Blok jalan dari browser. **PR → main. L1 selesai.**

## Fase 5 — Auth backend (Sen 07.30–09.30) · F-08, F-09

- [ ] Seed akun demo dengan password bcrypt (satu per role).
- [ ] `POST /auth/login`, `/auth/refresh`, `/auth/logout`, `GET /auth/me`. Refresh token disimpan sebagai hash, bisa dicabut.
- [ ] Middleware `RequireAuth` (cek access token) dan `RequireRole(...)`.
- [ ] Pasang di semua route sesuai PRD › Pengguna dan role. Cek kepemilikan: mahasiswa hanya data sendiri.
- [ ] Unit test: password salah, token kedaluwarsa, role tidak sesuai → 403.

**Selesai jika:** endpoint terlindungi sesuai matriks role, dicek dengan 3 akun demo. **PR → main.**

## Fase 6 — KRS + unit test (Sen 09.30–11.30) · F-10, F-12

- [ ] `service/krs_rules.go`: fungsi murni `ValidateKRS(input) error` untuk KRS-01..05, tanpa DB.
- [ ] Repository KRS + service yang memanggil aturan, **dalam transaksi** bersama insert.
- [ ] `GET /krs/me`, `POST /krs`, `DELETE /krs/:id` (K-03, K-04).
- [ ] Unit test minimal 8:
    1. Mahasiswa aktif, semua syarat terpenuhi → diterima
    2. Status `cuti` → ditolak
    3. Status `dropout` / `lulus` → ditolak
    4. Prasyarat belum lulus → ditolak
    5. Prasyarat masih `berjalan` → ditolak (A-07)
    6. Total tepat 24 SKS → diterima (edge)
    7. Total 25 SKS → ditolak (edge)
    8. Blok sudah lulus diambil lagi → ditolak
    9. Blok sebelumnya tidak lulus diambil lagi → diterima
    10. Blok sama dua kali di periode yang sama → ditolak
- [ ] `go test ./...` hijau.

**Selesai jika:** semua test lulus, endpoint KRS jalan. **PR → main.**

### Checkpoint Sen 12.00

- Fase 0–6 selesai **dan** waktu tersisa ≥ 30 menit dari jadwal → kerjakan L3 versi backend saja di Fase 9 (hitung nilai akhir, huruf, kelulusan, remedial, IPK + test F-19).
- Terlambat → L3 dilewati, tulis alasannya di README.
- **Hasil (Senin 13.30):** terlambat, saat itu masih di Fase 1. Checkpoint ini diganti dengan **checkpoint L2** (lihat Revisi jadwal).

## Fase 7 — Frontend L2 (Sen 12.00–13.30) · F-11

- [ ] Halaman login, simpan token, interceptor axios untuk refresh otomatis.
- [ ] `ProtectedRoute` per role + menu sesuai role.
- [ ] `features/krs/`: daftar blok tersedia, blok terpilih, total SKS / 24, tombol ambil/batal, pesan alasan penolakan dari backend.

**Selesai jika:** login 3 akun demo, masing-masing hanya melihat menu sesuai role, KRS jalan dari browser. **PR → main. L2 selesai.**

## Fase 8 — Dokumentasi (Sen 13.30–15.00)

- [ ] `README.md`: cara menjalankan (satu perintah), akun demo, level selesai + yang dilewati beserta alasan, asumsi (salin dari PRD), rencana 2 minggu, cara menjalankan test.
- [ ] `docs/ARSITEKTUR.md`: diagram lapisan, alur request, keputusan + trade-off (Gin, GORM tanpa AutoMigrate, tanpa branch `dev`, status lulus disimpan di `krs`, alasan TanStack Query).
- [ ] `docs/ERD.md`: diagram Mermaid tabel + relasi.
- [ ] `docs/API.md`: endpoint, contoh request/response, kode error.
- [ ] `docs/AI-USAGE-LOG.md`: lengkapi ringkasan, ≥ 5 entri, refleksi ≥ 2 kesalahan AI, bagian yang tidak diserahkan ke AI, pelajaran, bukti.

**PR → main.**

## Fase 9 — Buffer / L3 (Sen 15.00–16.30)

- [ ] **Wajib:** clone ulang repo ke folder baru → salin `.env.example` ke `.env` → `docker compose up` → login 3 akun → jalankan test. Perbaiki yang rusak.
- [ ] Jika lolos checkpoint L2: L3 backend (F-14, F-15, F-16 hitung + F-19 test). Update README.

## Freeze (Sen 23.00–23.30, revisi)

- [ ] Semua PR ter-merge ke `main`, repo **public**.
- [ ] Kirim link repository. Setelah itu tidak ada commit lagi.

## Urutan pemotongan jika terlambat

Potong dari atas ke bawah. Jangan pernah memotong dokumentasi atau test KRS.

1. L3 seluruhnya
2. Batal KRS (K-04)
3. Halaman frontend Blok cukup daftar + tambah (tanpa ubah)
4. Filter tambahan selain pencarian `q`
5. Logout + pencabutan refresh token (refresh tetap ada)
