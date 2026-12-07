# PRD — Sistem Akademik Fakultas Kedokteran UDINUS

Tanggal: 6 Desember 2026 · Penulis: Nabhan

## Ringkasan dan tujuan

Produk ini adalah modul akademik (SIAKAD) untuk Program Studi Kedokteran UDINUS: backend Go, frontend React + TypeScript, database PostgreSQL, dijalankan dengan satu perintah `docker compose up`. Dibangun sebagai jawaban tes kemampuan programmer, dengan deadline **Senin, 7 Desember 2026, 24.00 WIB** (semula tertulis 17.30, dikoreksi Senin siang; target aman 23.30).

**Target:** Level 1 dan Level 2 selesai dengan rapi dan ber-test. Level 3 dan Level 4 opsional karena keterbatasan waktu: dikerjakan hanya jika checkpoint L2 di PLAN lolos dan masih tersisa minimal 3 jam sebelum Fase 8 dokumentasi.

**Alasan target:** penilaian lebih menghargai kualitas daripada jumlah level (kedalaman level hanya 5%). Kebenaran aturan bisnis (25%) dan kualitas kode Go (20%) adalah bobot terbesar. Pengembang baru mengenal Go, dan semua kode harus bisa dia jelaskan sendiri.

**Kriteria sukses:**

- `docker compose up` menjalankan DB, backend, dan frontend tanpa langkah manual.
- Semua aturan bisnis L1–L2 berjalan di backend dan tercakup minimal 8 unit test.
- README, ARSITEKTUR.md, ERD, API.md, dan AI-USAGE-LOG.md lengkap.
- Riwayat commit bermakna sejak awal pengerjaan.

## Ruang lingkup

L1 dan L2 wajib selesai. L3 bersifat opsional. L4 tidak dikerjakan.

| Level | Status | Isi |
| --- | --- | --- |
| L1 Fondasi | Wajib | CRUD Mahasiswa, Blok (+ komponen penilaian), Dosen; validasi; pagination, filter, pencarian; migration + seed; Docker Compose; halaman daftar + form untuk Mahasiswa dan Blok dengan loading/error/empty state |
| L2 Auth & aturan bisnis | Wajib | Login JWT (access + refresh), password bcrypt, 3 role, otorisasi di backend, KRS Blok dengan aturan bisnis, route guard, halaman KRS, ≥ 8 unit test |
| L3 Penilaian | Opsional | Input nilai per komponen, nilai akhir + huruf, aturan kelulusan, remedial, IPS/IPK, transkrip + ekspor CSV, kunci nilai + audit log |
| L4 Koas / skalabilitas | Tidak dikerjakan (Opsional) | Ditulis di README sebagai fitur yang sengaja dilewati beserta alasannya |

**Di luar lingkup:** halaman CRUD Dosen di frontend (cukup API, karena soal hanya meminta halaman Mahasiswa dan Blok), registrasi akun mandiri, lupa password, upload file, notifikasi, deploy ke server publik.

## Pengguna dan role

Ada tiga role. Semua hak akses diperiksa di backend; frontend hanya menyembunyikan menu.

| Kemampuan | admin_akademik | dosen | mahasiswa |
| --- | --- | --- | --- |
| CRUD Mahasiswa, Dosen, Blok | Ya | Lihat saja | Tidak |
| Lihat daftar Blok | Ya | Ya | Ya |
| Lihat profil mahasiswa | Semua | Mahasiswa di blok yang diampu | Diri sendiri |
| Registrasi KRS Blok | Atas nama mahasiswa (API saja) | Tidak | Untuk diri sendiri |
| Input nilai (L3) | Semua blok | Hanya blok yang diampu | Tidak |
| Ubah nilai terkunci (L3) | Ya, wajib alasan | Tidak | Tidak |
| Lihat nilai dan transkrip | Semua | Blok yang diampu | Diri sendiri |

Akun login disimpan di tabel `users` (email, password hash, role) yang terhubung ke data mahasiswa atau dosen. Seed menyediakan satu akun demo per role.

## Kebutuhan fungsional

Setiap fitur punya kode (F-xx) yang dipakai di tabel traceability dan nama task.

### Level 1 — Fondasi

- **F-01 CRUD Mahasiswa.** Field: NIM, nama, email, angkatan, status.
    - NIM unik, format `A12.YYYY.NNNNN` (regex `^A12\.\d{4}\.\d{5}$`). Duplikat → 409.
    - Email valid dan unik. Status hanya `aktif|cuti|lulus|dropout`.
- **F-02 CRUD Blok + komponen penilaian.** Field: kode (unik), nama, SKS, semester (1–8), daftar komponen.
    - Tiap komponen: jenis (`MCQ|PBL|SKILLS_LAB|OSCE`), bobot, wajib (ya/tidak), nilai minimum lulus.
    - Total bobot harus tepat 100, jenis tidak boleh dobel dalam satu blok. Blok dan komponennya disimpan dalam satu transaksi.
    - Blok juga menyimpan daftar prasyarat dan dosen pengampu (dipakai L2/L3).
- **F-03 CRUD Dosen.** Field: NIDN (unik), nama, email. API saja.
- **F-04 List.** Semua list mendukung `page`, `page_size` (maks 100), pencarian `q`, dan filter (mahasiswa: status, angkatan; blok: semester).
- **F-05 Validasi dan error.** 400/422 untuk input salah, dengan pesan per field; 404 data tidak ada; 409 konflik.
- **F-06 Database dan Docker.** Migration versioned, seed data dummy, `docker compose up` menjalankan semuanya.
- **F-07 Frontend L1.** Halaman daftar + form tambah/ubah/hapus Mahasiswa dan Blok, dengan loading, error, dan empty state.

### Level 2 — Autentikasi, otorisasi, KRS

- **F-08 Login.** Email + password → access token (15 menit) dan refresh token (7 hari). Endpoint refresh dan logout.
- **F-09 Otorisasi role.** Middleware memeriksa role dan kepemilikan data di setiap endpoint. Akses ditolak → 403.
- **F-10 KRS Blok.** Mahasiswa memilih blok untuk periode akademik aktif. Aturan KRS-01 s.d. KRS-05 wajib dicek di backend. Mahasiswa boleh membatalkan KRS selama blok belum memiliki nilai.
- **F-11 Frontend L2.** Halaman login, route guard per role, halaman KRS Blok (daftar blok tersedia, blok terpilih, total SKS, pesan alasan jika ditolak).
- **F-12 Unit test aturan KRS.** Minimal 8 test case termasuk edge case.

### Level 3 — Penilaian (opsional)

- **F-13 Input nilai** per komponen per mahasiswa oleh dosen pengampu, nilai 0–100.
- **F-14 Nilai akhir, huruf, kelulusan** dihitung otomatis.
- **F-15 Remedial** satu kali per komponen yang gagal.
- **F-16 IPS/IPK dan transkrip**, ekspor CSV.
- **F-17 Kunci nilai dan audit log.**
- **F-18 Frontend L3.** Tabel input nilai dengan validasi per sel, halaman transkrip.
- **F-19 Test L3.** Rata-rata tinggi tapi satu komponen gagal, remedial, perhitungan IPK.

## Aturan bisnis

Semua aturan ditulis sebagai fungsi murni di layer service, supaya bisa di-unit-test tanpa database.

### Registrasi KRS Blok (L2)

Permintaan KRS ditolak jika salah satu aturan ini dilanggar. Respons 422 dengan kode alasan.

| Kode | Aturan | Contoh ditolak |
| --- | --- | --- |
| KRS-01 | Status mahasiswa harus `aktif` | Mahasiswa `cuti`, `lulus`, atau `dropout` |
| KRS-02 | Semua blok prasyarat sudah berstatus lulus | Ambil Blok 1.2 saat Blok 1.1 belum lulus atau masih berjalan |
| KRS-03 | Total SKS di periode yang sama ≤ 24 | Sudah 20 SKS, tambah blok 6 SKS |
| KRS-04 | Blok yang sama tidak boleh diambil lagi, kecuali percobaan sebelumnya tidak lulus | Mengambil ulang blok yang sudah lulus atau sedang berjalan |
| KRS-05 | Blok tidak boleh dobel di periode yang sama | Klik ambil dua kali |

Pengecekan dan penyimpanan dilakukan dalam satu transaksi, supaya dua request bersamaan tidak bisa menembus batas 24 SKS.

### Penilaian dan kelulusan blok (L3)

- Nilai akhir = Σ (nilai efektif komponen × bobot / 100).
- Huruf: A ≥ 80, B+ ≥ 75, B ≥ 70, C+ ≥ 65, C ≥ 60, D ≥ 50, E < 50.
- Lulus jika nilai akhir ≥ 60 **dan** setiap komponen wajib ≥ nilai minimumnya (60, OSCE 70).
- Remedial: satu kali per komponen yang gagal. Nilai efektif = max(nilai asli, min(nilai remedial, 70)).
- IPS/IPK = Σ (bobot huruf × SKS) / Σ SKS. Blok yang diulang memakai nilai percobaan terakhir.

**Contoh yang wajib jadi test:** MCQ 85 (40%), PBL 90 (20%), Skills Lab 88 (15%), OSCE 65 (25%) → nilai akhir 81,45 (A) tetapi **tidak lulus** karena OSCE < 70. Setelah remedial OSCE 80 → nilai efektif 70 → nilai akhir 82,70 → **lulus**.

### Kunci nilai dan audit (L3)

- Dosen memfinalisasi nilai satu blok; setelah itu nilai terkunci.
- Nilai terkunci hanya bisa diubah admin dengan alasan tertulis (wajib, tidak boleh kosong).
- Setiap perubahan nilai, terkunci atau belum, mencatat: siapa, kapan, nilai lama, nilai baru, alasan.

## Rancangan data

Ada 10 tabel untuk L1–L2 dan 3 tabel tambahan untuk L3. Semua relasi memakai foreign key; ERD gambar dibuat di `docs/ERD.md`.

| Tabel | Kolom utama | Relasi dan constraint | Indeks |
| --- | --- | --- | --- |
| `users` | id, email, password_hash, role | role ∈ 3 role; email unik | email (unik) |
| `mahasiswa` | id, user_id, nim, nama, email, angkatan, status | FK user_id; nim unik; CHECK status | nim (unik), (status, angkatan), nama |
| `dosen` | id, user_id, nidn, nama, email | FK user_id; nidn unik | nidn (unik) |
| `blok` | id, kode, nama, sks, semester | kode unik; CHECK sks > 0, semester 1–8 | kode (unik), semester |
| `komponen_penilaian` | id, blok_id, jenis, bobot, wajib, nilai_minimum | FK blok_id ON DELETE CASCADE; unik (blok_id, jenis) | blok_id |
| `blok_prasyarat` | blok_id, prasyarat_id | PK gabungan; CHECK blok_id ≠ prasyarat_id | prasyarat_id |
| `blok_dosen` | blok_id, dosen_id | PK gabungan | dosen_id |
| `periode_akademik` | id, nama, aktif | hanya satu periode aktif (unique partial index) | aktif |
| `krs` | id, mahasiswa_id, blok_id, periode_id, status | FK ke 3 tabel; status `berjalan\|lulus\|tidak_lulus`; unik (mahasiswa_id, blok_id, periode_id) | (mahasiswa_id, periode_id), blok_id |
| `refresh_tokens` | id, user_id, token_hash, expires_at, revoked | FK user_id | token_hash |
| `nilai` (L3) | id, krs_id, komponen_id, nilai, nilai_remedial | FK; unik (krs_id, komponen_id); CHECK 0–100 | krs_id |
| `audit_nilai` (L3) | id, nilai_id, user_id, nilai_lama, nilai_baru, alasan, created_at | FK; tidak pernah di-update | nilai_id |
| `penguncian` (L3) | krs_id atau blok+periode, locked_by, locked_at | bisa digabung jadi kolom `locked_at` di `krs` | — |

Status lulus disimpan di `krs` (bukan dihitung ulang setiap kali), sehingga aturan prasyarat dan larangan mengambil ulang cukup membaca satu tabel.

## Rancangan API

REST JSON dengan prefix `/api/v1`. Detail lengkap ditulis di `docs/API.md`.

| Method | Endpoint | Akses | Level |
| --- | --- | --- | --- |
| POST | `/auth/login`, `/auth/refresh`, `/auth/logout` | Publik / login | L2 |
| GET | `/auth/me` | Login | L2 |
| GET, POST | `/mahasiswa` | Admin (GET: admin, dosen) | L1 |
| GET, PUT, DELETE | `/mahasiswa/:id` | Admin; mahasiswa GET diri sendiri | L1 |
| GET, POST | `/dosen` | Admin | L1 |
| GET, PUT, DELETE | `/dosen/:id` | Admin | L1 |
| GET, POST | `/blok` | GET semua role; POST admin | L1 |
| GET, PUT, DELETE | `/blok/:id` | GET semua role; ubah admin | L1 |
| GET | `/krs/me` | Mahasiswa | L2 |
| POST | `/krs` | Mahasiswa (diri sendiri), admin | L2 |
| DELETE | `/krs/:id` | Pemilik KRS selama status `berjalan` dan belum ada nilai, admin | L2 |
| GET, PUT | `/blok/:id/nilai` | Dosen pengampu, admin | L3 |
| POST | `/blok/:id/nilai/finalisasi` | Dosen pengampu | L3 |
| GET | `/transkrip/me`, `/transkrip/me.csv` | Mahasiswa | L3 |
| GET | `/health` | Publik | L1 |

**Format list:** `GET /mahasiswa?page=1&page_size=20&q=budi&status=aktif` → `{"data": [...], "meta": {"page": 1, "page_size": 20, "total": 57}}`.

**Format error:** `{"error": {"code": "VALIDATION_ERROR", "message": "Input tidak valid", "fields": {"nim": "format harus A12.YYYY.NNNNN"}}}`.

| Status | Kapan |
| --- | --- |
| 400 | JSON rusak atau parameter tidak bisa dibaca |
| 401 | Token tidak ada, salah, atau kedaluwarsa |
| 403 | Role atau kepemilikan data tidak sesuai |
| 404 | Data tidak ditemukan |
| 409 | Duplikat (NIM, email, kode blok) |
| 422 | Lolos format tapi melanggar aturan (bobot ≠ 100, aturan KRS) |

## Kebutuhan non-fungsional dan stack

Stack dipilih karena paling umum dan mudah dipelajari, sambil tetap memenuhi semua ketentuan teknis wajib di soal.

| Bagian | Pilihan | Catatan |
| --- | --- | --- |
| Bahasa backend | Go 1.22+ | Struktur berlapis: handler → service → repository |
| Framework HTTP | Gin | Router, middleware, binding JSON |
| Akses DB | GORM + driver PostgreSQL | Query berparameter (aman SQL injection); transaksi `db.WithContext(ctx).Transaction(...)`; `AutoMigrate` tidak dipakai |
| Migration | golang-migrate, file `.sql` bernomor | Versioned, dijalankan otomatis saat container backend start |
| Database | PostgreSQL 16 | FK, CHECK, unique, indeks |
| Auth | golang-jwt v5 + bcrypt | Access 15 menit, refresh 7 hari disimpan sebagai hash |
| Validasi | go-playground/validator (bawaan Gin) + validasi custom | Pesan error per field |
| Test backend | `testing` + testify | Unit test aturan bisnis tanpa DB |
| Frontend | Vite + React + TypeScript | SPA, backend terpisah |
| Routing | React Router | Route guard per role |
| Data fetching | TanStack Query + axios | Cache, loading/error state, refresh token lewat interceptor |
| Form | React Hook Form + Zod | Validasi di sisi klien, server tetap memvalidasi ulang |
| UI | Tailwind CSS | Cepat, tanpa library komponen berat |
| Infrastruktur | Docker Compose: `db`, `backend`, `frontend` | Satu perintah `docker compose up` |

**Ketentuan wajib dari soal:**

- `context.Context` diteruskan dari handler sampai query DB.
- Tidak ada error yang ditelan: setiap error dikembalikan atau di-log, lalu dipetakan ke status HTTP.
- Tidak ada secret di repo; hanya `.env.example`. JWT secret dan password DB dibaca dari environment.
- Validasi dan otorisasi selalu di backend.
- Data pribadi dummy saja (nama dan NIM buatan).
- Git: branch per fitur, commit kecil dan deskriptif, label `(AI-assisted)` untuk commit yang dibantu AI.

## Asumsi

Asumsi berikut diambil karena soal tidak menjelaskannya, dan akan disalin ke README sesuai permintaan soal.

| No | Hal yang ambigu | Asumsi |
| --- | --- | --- |
| A-01 | "Maks 24 SKS per semester" | Dihitung per **periode akademik** (mis. 2026/2027 Ganjil), bukan per angka semester blok. Total SKS semua blok yang diambil di periode aktif, termasuk blok yang diulang, harus ≤ 24. Contoh: 3 blok semester 5 (24 SKS) + mengulang Blok 2.1 (6 SKS) = 30 SKS → ditolak. Hanya satu periode aktif, diisi lewat seed. |
| A-02 | Prasyarat blok tidak disebut di field L1 | Blok menyimpan daftar prasyarat (relasi blok ke blok). |
| A-03 | Jenis komponen penilaian | Empat jenis tetap: MCQ, PBL, Skills Lab, OSCE. Satu blok boleh memakai sebagian saja. |
| A-04 | "Komponen wajib" | Setiap komponen punya flag `wajib`. Default semua wajib. Nilai minimum 60, OSCE 70. |
| A-05 | Field Dosen tidak dijelaskan | NIDN, nama, email. |
| A-06 | Relasi dosen dan blok | Satu blok bisa diampu beberapa dosen. |
| A-07 | Blok yang belum ada nilainya | Dihitung "belum lulus": tidak memenuhi prasyarat dan tidak boleh diambil ulang. |
| A-08 | Bobot huruf untuk IPK | A=4, B+=3,5, B=3, C+=2,5, C=2, D=1, E=0. |
| A-09 | Nilai yang masuk IPK saat blok diulang | Nilai percobaan terakhir. |
| A-10 | Remedial lebih rendah dari nilai asli | Nilai efektif = max(nilai asli, min(remedial, 70)). |
| A-11 | Siapa yang mengunci nilai | Dosen pengampu memfinalisasi per blok per periode. |
| A-12 | Format NIM | `A12.YYYY.NNNNN`, dengan YYYY = angkatan. |
| A-13 | Hapus data yang sudah dipakai | Mahasiswa atau blok yang sudah punya KRS tidak bisa dihapus (409). |

## Traceability

Setiap poin soal untuk L1–L3 dan ketentuan wajib sudah terpetakan ke fitur PRD. Kolom terakhir dipakai sebagai checklist saat pengerjaan.

| Poin di soal | Fitur / bagian PRD | Selesai |
| --- | --- | --- |
| L1: CRUD Mahasiswa, Blok, Dosen | F-01, F-02, F-03 | [ ] |
| L1: NIM unik, format, status | F-01 | [ ] |
| L1: Komponen penilaian, total bobot 100 | F-02 | [ ] |
| L1: Validasi + status code tepat | F-05, Rancangan API | [ ] |
| L1: Pagination, filter, pencarian | F-04 | [ ] |
| L1: PostgreSQL, migration, seed | F-06 | [ ] |
| L1: `docker compose up` | F-06 | [ ] |
| L1: Halaman daftar + form Mahasiswa dan Blok, 3 state | F-07 | [ ] |
| L2: JWT access + refresh, password hash | F-08 | [ ] |
| L2: 3 role dan hak aksesnya | F-09, Pengguna dan role | [ ] |
| L2: Prasyarat, maks 24 SKS, tidak dobel, status | F-10, KRS-01 s.d. KRS-05 | [ ] |
| L2: Login, route guard, halaman KRS | F-11 | [ ] |
| L2: ≥ 8 unit test | F-12 | [ ] |
| L3: Input nilai per komponen | F-13 | [ ] |
| L3: Nilai akhir, huruf, kelulusan | F-14 | [ ] |
| L3: Remedial maks 70 | F-15 | [ ] |
| L3: IPK/IPS, transkrip, ekspor | F-16 | [ ] |
| L3: Kunci nilai + audit log | F-17 | [ ] |
| L3: Tabel input nilai, halaman transkrip | F-18 | [ ] |
| L3: Test kasus khusus | F-19 | [ ] |
| Wajib: handler/service/repository, context, tanpa SQL injection, error tidak ditelan | Kebutuhan non-fungsional | [ ] |
| Wajib: migration versioned, indeks, FK, transaksi | Rancangan data, F-02, KRS | [ ] |
| Wajib: `.env.example`, validasi + otorisasi di server | Kebutuhan non-fungsional | [ ] |
| Wajib: data dummy, commit bermakna | Kebutuhan non-fungsional | [ ] |
| L4 | Tidak dikerjakan, alasan di README | — |

## Deliverable dan dokumentasi

Repository GitHub public harus dikirim sebelum Senin 24.00 (target 23.30). Commit setelah itu tidak dinilai.

```
/backend            Go: cmd/, internal/{handler,service,repository,model,middleware}, migrations/
/frontend           Vite + React + TS
/docs
  PRD.md            dokumen ini
  PLAN.md           rencana eksekusi
  ARSITEKTUR.md     diagram + keputusan desain + trade-off
  ERD.md            desain database
  API.md            daftar endpoint
  AI-USAGE-LOG.md   wajib
docker-compose.yml
.env.example
CLAUDE.md           instruksi AI (bukti pendukung)
README.md
```

**README wajib memuat:** cara menjalankan dengan satu perintah, akun demo per role, level yang selesai dan yang sengaja dilewati beserta alasannya, asumsi (bagian Asumsi di atas), rencana 2 minggu ke depan, dan cara menjalankan test.

**AI-USAGE-LOG.md:** ringkasan tool/model dan persentase kode AI; minimal 5 entri log (tugas, prompt, hasil, verifikasi, koreksi); refleksi minimal 2 kesalahan AI; bagian yang sengaja tidak diserahkan ke AI; bukti berupa `CLAUDE.md`, label commit `(AI-assisted)`, dan cuplikan sesi. Log diisi **selama** pengerjaan, bukan di akhir.

## Keputusan

Keputusan berikut disepakati pada 6 Desember 2026 dan menjadi dasar rencana eksekusi.

| No | Topik | Keputusan |
| --- | --- | --- |
| K-01 | Asumsi A-01 s.d. A-13 | Disetujui semua. A-01: batas 24 SKS dihitung dari total blok di periode aktif. |
| K-02 | Ekspor transkrip (L3) | CSV saja. |
| K-03 | KRS oleh admin | Boleh lewat API `POST /krs` dengan aturan KRS-01 s.d. KRS-05 tetap berlaku. Tidak ada halaman frontend khusus admin. |
| K-04 | Batal KRS | Boleh selama blok belum memiliki nilai (`DELETE /krs/:id`). Fitur pertama yang dipotong jika waktu mepet. |
| K-05 | Status setup | Menunggu konfirmasi: repo GitHub, Go, Docker, Node. |
