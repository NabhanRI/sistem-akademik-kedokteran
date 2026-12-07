BEGIN;

-- Extension untuk pencarian teks ILIKE '%...%' yang bisa memakai indeks.
CREATE EXTENSION IF NOT EXISTS pg_trgm;

CREATE TABLE users (
    id            BIGSERIAL PRIMARY KEY,
    email         TEXT        NOT NULL UNIQUE,
    password_hash TEXT        NOT NULL,
    role          TEXT        NOT NULL CHECK (role IN ('admin_akademik', 'dosen', 'mahasiswa')),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE mahasiswa (
    id         BIGSERIAL PRIMARY KEY,
    user_id    BIGINT      UNIQUE REFERENCES users (id) ON DELETE SET NULL,
    nim        TEXT        NOT NULL UNIQUE CHECK (nim ~ '^A12\.[0-9]{4}\.[0-9]{5}$'),
    nama       TEXT        NOT NULL,
    email      TEXT        NOT NULL UNIQUE,
    angkatan   SMALLINT    NOT NULL CHECK (angkatan BETWEEN 2000 AND 2100),
    status     TEXT        NOT NULL DEFAULT 'aktif'
                           CHECK (status IN ('aktif', 'cuti', 'lulus', 'dropout')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_mahasiswa_status_angkatan ON mahasiswa (status, angkatan);
CREATE INDEX idx_mahasiswa_nama_trgm ON mahasiswa USING GIN (nama gin_trgm_ops);

CREATE TABLE dosen (
    id         BIGSERIAL PRIMARY KEY,
    user_id    BIGINT      UNIQUE REFERENCES users (id) ON DELETE SET NULL,
    nidn       TEXT        NOT NULL UNIQUE,
    nama       TEXT        NOT NULL,
    email      TEXT        NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_dosen_nama_trgm ON dosen USING GIN (nama gin_trgm_ops);

CREATE TABLE blok (
    id         BIGSERIAL PRIMARY KEY,
    kode       TEXT        NOT NULL UNIQUE,
    nama       TEXT        NOT NULL,
    sks        SMALLINT    NOT NULL CHECK (sks > 0),
    semester   SMALLINT    NOT NULL CHECK (semester BETWEEN 1 AND 8),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_blok_semester ON blok (semester);
CREATE INDEX idx_blok_nama_trgm ON blok USING GIN (nama gin_trgm_ops);

-- UNIQUE (blok_id, jenis) sekaligus menjadi indeks untuk pencarian per blok.
-- Aturan "total bobot = 100" dicek di service (CHECK hanya melihat satu baris).
CREATE TABLE komponen_penilaian (
    id            BIGSERIAL PRIMARY KEY,
    blok_id       BIGINT      NOT NULL REFERENCES blok (id) ON DELETE CASCADE,
    jenis         TEXT        NOT NULL CHECK (jenis IN ('MCQ', 'PBL', 'SKILLS_LAB', 'OSCE')),
    bobot         SMALLINT    NOT NULL CHECK (bobot BETWEEN 1 AND 100),
    wajib         BOOLEAN     NOT NULL DEFAULT true,
    nilai_minimum SMALLINT    NOT NULL CHECK (nilai_minimum BETWEEN 0 AND 100),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT uq_komponen_blok_jenis UNIQUE (blok_id, jenis)
);

-- Blok yang menjadi prasyarat blok lain tidak boleh dihapus (RESTRICT).
CREATE TABLE blok_prasyarat (
    blok_id      BIGINT NOT NULL REFERENCES blok (id) ON DELETE CASCADE,
    prasyarat_id BIGINT NOT NULL REFERENCES blok (id) ON DELETE RESTRICT,
    PRIMARY KEY (blok_id, prasyarat_id),
    CONSTRAINT chk_prasyarat_bukan_diri_sendiri CHECK (blok_id <> prasyarat_id)
);
CREATE INDEX idx_blok_prasyarat_prasyarat ON blok_prasyarat (prasyarat_id);

CREATE TABLE blok_dosen (
    blok_id  BIGINT NOT NULL REFERENCES blok (id) ON DELETE CASCADE,
    dosen_id BIGINT NOT NULL REFERENCES dosen (id) ON DELETE CASCADE,
    PRIMARY KEY (blok_id, dosen_id)
);
CREATE INDEX idx_blok_dosen_dosen ON blok_dosen (dosen_id);

CREATE TABLE periode_akademik (
    id         BIGSERIAL PRIMARY KEY,
    nama       TEXT        NOT NULL UNIQUE,
    aktif      BOOLEAN     NOT NULL DEFAULT false,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
-- Hanya boleh ada SATU baris dengan aktif = true.
CREATE UNIQUE INDEX uq_periode_satu_aktif ON periode_akademik (aktif) WHERE aktif;

-- RESTRICT: mahasiswa/blok/periode yang sudah dipakai KRS tidak bisa dihapus (A-13).
-- UNIQUE (mahasiswa_id, blok_id, periode_id): pengaman KRS-05 di level DB.
CREATE TABLE krs (
    id           BIGSERIAL PRIMARY KEY,
    mahasiswa_id BIGINT      NOT NULL REFERENCES mahasiswa (id) ON DELETE RESTRICT,
    blok_id      BIGINT      NOT NULL REFERENCES blok (id) ON DELETE RESTRICT,
    periode_id   BIGINT      NOT NULL REFERENCES periode_akademik (id) ON DELETE RESTRICT,
    status       TEXT        NOT NULL DEFAULT 'berjalan'
                             CHECK (status IN ('berjalan', 'lulus', 'tidak_lulus')),
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT uq_krs_mahasiswa_blok_periode UNIQUE (mahasiswa_id, blok_id, periode_id)
);
CREATE INDEX idx_krs_mahasiswa_periode ON krs (mahasiswa_id, periode_id);
CREATE INDEX idx_krs_blok ON krs (blok_id);

CREATE TABLE refresh_tokens (
    id         BIGSERIAL PRIMARY KEY,
    user_id    BIGINT      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    token_hash TEXT        NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    revoked    BOOLEAN     NOT NULL DEFAULT false,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_refresh_tokens_user ON refresh_tokens (user_id);

COMMIT;
