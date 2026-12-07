-- Data dummy untuk development dan uji aturan KRS (PRD F-06).
-- Semua nama, NIM, NIDN, dan email adalah buatan (domain .test).
-- Dijalankan oleh database.Seed di dalam satu transaksi, jadi tidak perlu BEGIN/COMMIT di sini.

-- Periode: dua periode lampau + satu periode aktif.
INSERT INTO periode_akademik (nama, aktif) VALUES
    ('2025/2026 Ganjil', false),
    ('2025/2026 Genap',  false),
    ('2026/2027 Ganjil', true);

INSERT INTO dosen (nidn, nama, email) VALUES
    ('0601018801', 'dr. Andi Pratama, M.Biomed', 'andi.pratama@dosen.siakad.test'),
    ('0602028902', 'dr. Bella Kusuma, Sp.JP',    'bella.kusuma@dosen.siakad.test'),
    ('0603039003', 'dr. Candra Wijaya, Sp.N',    'candra.wijaya@dosen.siakad.test');

-- Semua blok 6 SKS. Lima blok semester 5 dipakai untuk uji batas 24 SKS (KRS-03).
INSERT INTO blok (kode, nama, sks, semester) VALUES
    ('B1.1', 'Biomedik Dasar',         6, 1),
    ('B1.2', 'Sel dan Jaringan',       6, 1),
    ('B2.1', 'Kardiovaskular',         6, 3),
    ('B2.2', 'Respirasi',              6, 3),
    ('B3.1', 'Gastrointestinal',       6, 5),
    ('B3.2', 'Neuropsikiatri',         6, 5),
    ('B3.3', 'Endokrin dan Metabolik', 6, 5),
    ('B3.4', 'Muskuloskeletal',        6, 5),
    ('B3.5', 'Integumen',              6, 5);

-- Komponen standar (total bobot 100) untuk semua blok kecuali B1.1.
INSERT INTO komponen_penilaian (blok_id, jenis, bobot, wajib, nilai_minimum)
SELECT b.id, k.jenis, k.bobot, true, k.nilai_minimum
FROM blok b
CROSS JOIN (VALUES
    ('MCQ',        40, 60),
    ('PBL',        20, 60),
    ('SKILLS_LAB', 15, 60),
    ('OSCE',       25, 70)
) AS k (jenis, bobot, nilai_minimum)
WHERE b.kode <> 'B1.1';

-- B1.1 tanpa OSCE (A-03: satu blok boleh memakai sebagian jenis komponen).
INSERT INTO komponen_penilaian (blok_id, jenis, bobot, wajib, nilai_minimum)
SELECT b.id, k.jenis, k.bobot, true, k.nilai_minimum
FROM blok b
CROSS JOIN (VALUES
    ('MCQ',        50, 60),
    ('PBL',        30, 60),
    ('SKILLS_LAB', 20, 60)
) AS k (jenis, bobot, nilai_minimum)
WHERE b.kode = 'B1.1';

-- Rantai prasyarat: B1.1 -> B1.2 -> (B2.1, B2.2); B2.1 -> B3.1.
INSERT INTO blok_prasyarat (blok_id, prasyarat_id)
SELECT b.id, p.id
FROM (VALUES
    ('B1.2', 'B1.1'),
    ('B2.1', 'B1.2'),
    ('B2.2', 'B1.2'),
    ('B3.1', 'B2.1')
) AS v (blok, prasyarat)
JOIN blok b ON b.kode = v.blok
JOIN blok p ON p.kode = v.prasyarat;

INSERT INTO blok_dosen (blok_id, dosen_id)
SELECT b.id, d.id
FROM (VALUES
    ('B1.1', '0601018801'), ('B1.2', '0601018801'),
    ('B2.1', '0602028902'), ('B2.2', '0602028902'), ('B3.1', '0602028902'),
    ('B3.2', '0603039003'), ('B3.3', '0603039003'),
    ('B3.4', '0603039003'), ('B3.5', '0603039003')
) AS v (blok, nidn)
JOIN blok b ON b.kode = v.blok
JOIN dosen d ON d.nidn = v.nidn;

INSERT INTO mahasiswa (nim, nama, email, angkatan, status) VALUES
    -- Empat mahasiswa skenario uji KRS (lihat bagian krs di bawah)
    ('A12.2024.00001', 'Ahmad Fauzi',     'ahmad.fauzi@mhs.siakad.test',     2024, 'aktif'),
    ('A12.2024.00002', 'Bunga Lestari',   'bunga.lestari@mhs.siakad.test',   2024, 'aktif'),
    ('A12.2024.00003', 'Citra Maharani',  'citra.maharani@mhs.siakad.test',  2024, 'aktif'),
    ('A12.2022.00001', 'Dimas Prasetyo',  'dimas.prasetyo@mhs.siakad.test',  2022, 'aktif'),
    -- Status selain aktif (KRS-01)
    ('A12.2024.00004', 'Eka Putri',       'eka.putri@mhs.siakad.test',       2024, 'cuti'),
    ('A12.2020.00001', 'Fikri Ramadhan',  'fikri.ramadhan@mhs.siakad.test',  2020, 'lulus'),
    ('A12.2021.00001', 'Gita Anggraini',  'gita.anggraini@mhs.siakad.test',  2021, 'dropout'),
    -- Mahasiswa aktif tanpa riwayat KRS
    ('A12.2024.00005', 'Hana Safitri',    'hana.safitri@mhs.siakad.test',    2024, 'aktif'),
    ('A12.2024.00006', 'Irfan Hakim',     'irfan.hakim@mhs.siakad.test',     2024, 'aktif'),
    ('A12.2023.00001', 'Joko Santoso',    'joko.santoso@mhs.siakad.test',    2023, 'aktif'),
    ('A12.2023.00002', 'Kirana Ayu',      'kirana.ayu@mhs.siakad.test',      2023, 'aktif'),
    ('A12.2023.00003', 'Lukman Hidayat',  'lukman.hidayat@mhs.siakad.test',  2023, 'aktif'),
    ('A12.2023.00004', 'Maya Sari',       'maya.sari@mhs.siakad.test',       2023, 'aktif'),
    ('A12.2022.00002', 'Nanda Putra',     'nanda.putra@mhs.siakad.test',     2022, 'aktif'),
    ('A12.2022.00003', 'Oki Setiawan',    'oki.setiawan@mhs.siakad.test',    2022, 'aktif');

-- Skenario uji aturan KRS:
--   A12.2024.00001 (A): B1.1, B1.2 lulus              -> boleh ambil B2.1 / B2.2 (KRS-02)
--   A12.2024.00002 (B): B1.2 tidak_lulus               -> boleh mengulang B1.2 (KRS-04)
--   A12.2024.00003 (C): B1.1 berjalan di periode aktif -> tidak boleh ambil B1.2 (A-07),
--                                                         tidak boleh ambil B1.1 lagi (KRS-04/05)
--   A12.2022.00001 (D): B1.1, B1.2, B2.1, B2.2 lulus  -> boleh B3.1..B3.4 (24 SKS),
--                                                         B3.5 ditolak karena jadi 30 SKS (KRS-03)
INSERT INTO krs (mahasiswa_id, blok_id, periode_id, status)
SELECT m.id, b.id, p.id, v.status
FROM (VALUES
    ('A12.2024.00001', 'B1.1', '2025/2026 Ganjil', 'lulus'),
    ('A12.2024.00001', 'B1.2', '2025/2026 Genap',  'lulus'),
    ('A12.2024.00002', 'B1.1', '2025/2026 Ganjil', 'lulus'),
    ('A12.2024.00002', 'B1.2', '2025/2026 Genap',  'tidak_lulus'),
    ('A12.2024.00003', 'B1.1', '2026/2027 Ganjil', 'berjalan'),
    ('A12.2022.00001', 'B1.1', '2025/2026 Ganjil', 'lulus'),
    ('A12.2022.00001', 'B1.2', '2025/2026 Ganjil', 'lulus'),
    ('A12.2022.00001', 'B2.1', '2025/2026 Genap',  'lulus'),
    ('A12.2022.00001', 'B2.2', '2025/2026 Genap',  'lulus')
) AS v (nim, blok, periode, status)
JOIN mahasiswa m ON m.nim = v.nim
JOIN blok b ON b.kode = v.blok
JOIN periode_akademik p ON p.nama = v.periode;