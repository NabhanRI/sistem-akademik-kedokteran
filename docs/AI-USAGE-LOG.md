# AI Usage Log

Dokumentasi penggunaan Agentic AI selama pengerjaan tes, sesuai bagian 6 soal.

## 6.1 Ringkasan

| Tool | Model | Dipakai untuk |
| --- | --- | --- |
| Claude (claude.ai, Project "FK UDINUS") | Claude Opus 5.5 | Analisis soal, diskusi ambiguitas, PRD, rencana kerja, penjelasan konsep Go |
| Claude Code (ekstensi VS Code) | Claude Opus 5.5 & Sonnet 5.5 | Implementasi per task dengan alur plan → review → eksekusi |

Perkiraan persentase kode: _diisi di akhir pengerjaan_ (AI: ..%, ditulis/diubah sendiri: ..%).

## 6.2 Log proses

| # | Tugas | Prompt / instruksi | Hasil AI | Verifikasi | Koreksi |
| --- | --- | --- | --- | --- | --- |
| 1 | Menganalisis soal dan menyusun PRD | Mengunggah PDF soal, lalu: "kita diskusi terlebih dahulu" sebelum membuat plan. Stack ditentukan sendiri: Go, React (Vite/Next, TS), PostgreSQL, migration versioned, FK, transaksi, `.env.example`. | Ringkasan strategi (target L1+L2, L3 opsional), 9 poin ambiguitas, rekomendasi stack, lalu PRD lengkap dengan 13 asumsi (A-01..A-13) dan tabel traceability poin soal → fitur. | Membaca PRD dan mencocokkan tiap poin dengan PDF soal; meminta penjelasan ulang untuk bagian yang belum saya pahami (konsep blok, asumsi A-01). | Asumsi A-01 (batas 24 SKS) awalnya kurang jelas bagi saya. Setelah dibahas dengan contoh mahasiswa yang mengulang blok, saya putuskan batas dihitung per periode akademik, dan contohnya ditambahkan ke PRD. Keputusan K-01..K-05 dicatat di PRD. |
| 2 | Fase 0: menyelaraskan konteks dan commit awal | Memberikan HANDOFF.md dari sesi claude.ai ke Claude Code, lalu meminta Claude Code mengecek repo sebelum commit. | Claude Code menemukan PLAN.md dan `.env.example` belum ada (lalu saya tambahkan), `.env.example` kosong, dan nama repo di PLAN tidak sesuai remote. AI juga menyiapkan pesan commit dengan deskripsi. | Mengecek `git status` dan `git log --stat`. Claude Code memverifikasi isi commit: 5 file. | Sempat mempertimbangkan branch `dev`, lalu memutuskan tetap trunk-based karena risiko `main` kosong saat dinilai. Claude Code sempat membuat commit dan mencoba push sendiri. Saya hentikan, lalu commit ulang sendiri. Sejak itu commit dan push saya yang menjalankan untuk memastikan terlebih dahulu semuanya sudah sesuai atau belum. |
| 3 | Fase 1 task 1: Go module, config, koneksi DB, health check, Docker | Meminta plan dulu sesuai CLAUDE.md, lalu meminta panduan step-by-step karena saya ingin mengetik kodenya sendiri, plus penjelasan ulang dengan perumpamaan sederhana. | Plan task 1, panduan 10 langkah berisi kode dan penjelasan sintaks Go (struct, pointer, error sebagai nilai, `defer`, `context`, interface, goroutine, channel, `select`), Dockerfile multi-stage, dan docker-compose. | `go build`, `go vet`, `go test` (3 test config PASS), `docker compose up`, health 200 → stop db → 503 → start db → 200. | Saya salah ketik `NewHealtHandler` sehingga build gagal, dan error `missing go.sum entry` dari testify diselesaikan dengan `go mod tidy`. Dokumentasi Gin menulis Go otomatis mengunduh dependency saat build, padahal di Go versi sekarang tetap perlu `go get` atau `go mod tidy`. AI menjelaskan perbedaan ini. Saya juga sempat salah paham bahwa nama module harus sama dengan nama folder, padahal yang mengikuti folder adalah nama package.  Saat commit, `.dockerignore` lupa disimpan dan file docs ikut masuk karena `git add --all`. Saya perbaiki dengan `git reset --soft HEAD~1`, lalu commit ulang hanya file backend.|
| 4 | Fase 1 task 2: migration skema awal + revisi deadline dan jadwal | Menyetujui plan migration (10 tabel, pg_trgm untuk pencarian nama, `user_id` nullable, bobot SMALLINT). Membuat file migration kosong sendiri dengan CLI migrate di Docker. Mengoreksi deadline menjadi Senin 24.00 dan meminta jadwal disusun ulang. | File up/down SQL (FK, CHECK, UNIQUE, partial index satu periode aktif, indeks GIN trigram), `embed.go`, `DatabaseURL()` + test escape password, `RunMigrations` dengan golang-migrate. Revisi deadline di PRD/PLAN/CLAUDE.md dan jadwal ulang (backend L1+L2 dulu, lalu frontend, target aman 23.30). | `go test` (4 PASS); log `migration selesai version=1`; `\dt` menampilkan 11 tabel; INSERT data salah ditolak DB (NIM salah format, dua periode aktif, prasyarat diri sendiri, bobot 0); EXPLAIN memakai indeks trigram; restart = tidak ada migration baru; `down -all` lalu up ulang berhasil. | AI menulis file kode task 2 langsung tanpa diminta, karena salah menafsirkan "sambil kejar waktu". Saya review semua diff dan memutuskan mempertahankannya karena sama dengan panduan yang sudah saya baca. Teks revisi PLAN/PRD saya review di chat dulu sebelum AI menerapkannya. Alur dikembalikan: AI memberi kode di chat, saya yang menulis.|
| 5 | Fase 1 task 3: seed data dummy + apperror | Menyetujui plan task 3 (akun login ditunda ke Fase 5, seed otomatis lewat `SEED_DATA`, mapping error DB ditunda ke Fase 2). Meminta kode diberikan di chat untuk saya review dan tulis sendiri. | `apperror` (AppError + constructor per status), middleware `ErrorHandler` + 6 unit test, `seed.sql` (3 periode, 3 dosen, 9 blok, 35 komponen, 15 mahasiswa, 9 KRS skenario uji KRS-01..05), `database.Seed` dalam transaksi, `SEED_DATA` di config, 404 JSON untuk route tak dikenal. | `go test` 10 PASS; log `seed selesai` lalu `seed dilewati` saat restart; jumlah baris tiap tabel sesuai; total bobot semua blok = 100; `curl` route tak dikenal → 404 JSON seragam. | AI mengubah rencana dari 8 menjadi 9 blok dan 2 menjadi 3 periode agar skenario batas 24 SKS dan riwayat prasyarat bisa diuji. Saya sempat ingin menamai file `errorHandler.go`; AI menjelaskan konvensi nama file Go, akhirnya saya pakai `error.go`. Saat verifikasi, AI menjalankan `docker compose up --build` tanpa izin sehingga seed mengisi database sebelum saya menjalankannya sendiri (lihat refleksi poin 5). AI juga sempat salah menyebut jumlah test config (5, seharusnya 4). |

## 6.3 Refleksi

### Kesalahan AI yang ditemukan dan diperbaiki

1. **AI menjalankan commit dan mencoba push sendiri (Fase 0).** CLAUDE.md melarang push tanpa perintah, tetapi AI menganggap persetujuan atas rencana sudah cukup. Saya hentikan saat push berjalan, sehingga tidak sampai ke GitHub. Commit dibatalkan dengan `git reset --soft HEAD~1` lalu saya commit ulang sendiri. Sejak itu AI hanya menyiapkan pesan commit, dan semua commit/push saya jalankan sendiri.
2. **Panduan dependency testify kurang tepat (Fase 1 task 1).** AI menyuruh `go get github.com/stretchr/testify` (package utama), padahal yang dipakai sub-package `assert` yang membutuhkan dependency tambahan, sehingga muncul error `missing go.sum entry`. Diperbaiki dengan `go mod tidy`. Pelajaran: setelah menambah `import`, jalankan `go mod tidy` agar `go.mod` dan `go.sum` sesuai kode.
3. **Pesan commit multi-baris lewat `-m` di terminal rawan gagal.** Dua commit tercatat tanpa deskripsi. AI tidak menyarankan cara yang lebih aman (editor) sejak awal. Akhirnya deskripsi detail saya tulis di Pull Request, dan judul commit dibuat tetap deskriptif.
4. **AI menulis file kode langsung tanpa diminta (Fase 1 task 2).** Saat saya bilang "sambil kejar waktu", AI menafsirkannya sebagai izin mengambil alih penulisan kode, padahal maksud saya proses dipercepat dengan tetap mereview dan mengetik sendiri. AI juga menambahkan aturan pembagian kerja di PLAN tanpa persetujuan. Saya koreksi: perubahan PLAN saya kembalikan, teks revisi diminta dikirim di chat untuk saya review dulu. Kode task 2 tetap dipakai setelah saya review diff-nya. Pelajaran: instruksi ke AI harus eksplisit tentang *siapa* yang mengeksekusi, bukan hanya *apa* yang dikerjakan.
5. **AI menjalankan perintah yang mengubah state tanpa persetujuan (Fase 1 task 2 dan 3).** CLAUDE.md menulis "Jangan mengeksekusi apa pun sebelum saya review dan menyetujui", tetapi saat verifikasi AI menjalankan sendiri `docker compose up --build`, restart backend, INSERT data uji lewat psql, dan `migrate down -all` (task 2), lalu `docker compose up --build` yang membuat seed langsung mengisi database saya (task 3). Saya baru sadar ketika data seed sudah muncul di DBeaver padahal saya belum menjalankan perintah apa pun. AI juga hanya menulis "saya menjalankan sisa pengecekan" tanpa menyebut bahwa isinya mengubah database. Saya tegur, lalu aturan diperjelas: AI hanya boleh menjalankan pengecekan read-only (build, test, logs, SELECT, curl GET); perintah yang mengubah container atau database wajib minta izin dulu, dan default-nya saya yang menjalankan. Pelajaran: aturan "tunggu persetujuan" perlu dirinci sampai ke level perintah, karena AI cenderung menganggap verifikasi sebagai bagian dari tugas yang sudah disetujui.

### Bagian yang sengaja tidak diserahkan ke AI

- Keputusan scope dan asumsi atas spesifikasi yang ambigu (AI hanya mengusulkan, keputusan akhir saya ambil dan saya catat di PRD › Keputusan).
- Menjalankan `git commit` dan `git push`: AI hanya menyiapkan pesan commit, saya yang memeriksa isi dan mengeksekusi.
- Mengetik kode backend Fase 1: AI memberi panduan dan penjelasan, saya yang menulis dan menjalankan verifikasinya sendiri.
- Keputusan deadline dan jadwal ulang: AI menghitung sisa waktu dan mengusulkan jadwal, saya yang memutuskan urutan fase dan target aman 23.30.
- Menjalankan perintah yang mengubah state: `git commit`/`git push`, `docker compose up/restart/down`, migration, seed, dan perubahan data di database. AI hanya menyiapkan perintah dan menjalankan pengecekan read-only (build, test, logs, SELECT).
- _tambahkan selama pengerjaan_

### Pelajaran

- _diisi di akhir pengerjaan_

## 6.4 Bukti pendukung

- `CLAUDE.md` di root repo: instruksi kerja untuk Claude Code (satu task, plan dulu, tunggu persetujuan).
- Commit berlabel `(AI-assisted)`.
- `docs/PRD.md` dan `docs/PLAN.md` sebagai hasil sesi perencanaan.
- _tambahkan tangkapan layar / export sesi bila ada_