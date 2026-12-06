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
| 2 | | | | | |
| 3 | | | | | |
| 4 | | | | | |
| 5 | | | | | |

## 6.3 Refleksi

### Kesalahan AI yang ditemukan dan diperbaiki

1. _diisi selama pengerjaan_
2. _diisi selama pengerjaan_

### Bagian yang sengaja tidak diserahkan ke AI

- Keputusan scope dan asumsi atas spesifikasi yang ambigu (AI hanya mengusulkan, keputusan akhir saya ambil dan saya catat di PRD › Keputusan).
- _tambahkan selama pengerjaan_

### Pelajaran

- _diisi di akhir pengerjaan_

## 6.4 Bukti pendukung

- `CLAUDE.md` di root repo: instruksi kerja untuk Claude Code (satu task, plan dulu, tunggu persetujuan).
- Commit berlabel `(AI-assisted)`.
- `docs/PRD.md` dan `docs/PLAN.md` sebagai hasil sesi perencanaan.
- _tambahkan tangkapan layar / export sesi bila ada_