# ERD

Diturunkan dari `backend/migrations/000001_init_schema.up.sql`. GitHub merender diagram Mermaid di bawah secara otomatis.

```mermaid
erDiagram
    users ||--o| mahasiswa : "akun (opsional)"
    users ||--o| dosen : "akun (opsional)"
    users ||--o{ refresh_tokens : memiliki

    blok ||--|{ komponen_penilaian : "dinilai lewat"
    blok ||--o{ blok_prasyarat : "membutuhkan"
    blok ||--o{ blok_prasyarat : "menjadi prasyarat"
    blok ||--o{ blok_dosen : diampu
    dosen ||--o{ blok_dosen : mengampu

    mahasiswa ||--o{ krs : mengambil
    blok ||--o{ krs : diambil
    periode_akademik ||--o{ krs : "berlaku di"

    users {
        bigint id PK
        text email UK
        text password_hash
        text role "admin_akademik | dosen | mahasiswa"
    }
    mahasiswa {
        bigint id PK
        bigint user_id FK, UK "nullable"
        text nim UK "A12.YYYY.NNNNN"
        text nama
        text email UK
        smallint angkatan
        text status "aktif | cuti | lulus | dropout"
    }
    dosen {
        bigint id PK
        bigint user_id FK, UK "nullable"
        text nidn UK
        text nama
        text email UK
    }
    blok {
        bigint id PK
        text kode UK
        text nama
        smallint sks
        smallint semester "1-8"
    }
    komponen_penilaian {
        bigint id PK
        bigint blok_id FK
        text jenis "MCQ | PBL | SKILLS_LAB | OSCE"
        smallint bobot "1-100"
        boolean wajib
        smallint nilai_minimum "0-100"
    }
    blok_prasyarat {
        bigint blok_id PK, FK
        bigint prasyarat_id PK, FK
    }
    blok_dosen {
        bigint blok_id PK, FK
        bigint dosen_id PK, FK
    }
    periode_akademik {
        bigint id PK
        text nama UK
        boolean aktif "maks. satu true"
    }
    krs {
        bigint id PK
        bigint mahasiswa_id FK
        bigint blok_id FK
        bigint periode_id FK
        text status "berjalan | lulus | tidak_lulus"
    }
    refresh_tokens {
        bigint id PK
        bigint user_id FK
        text token_hash UK
        timestamptz expires_at
        boolean revoked
    }
```

Semua tabel utama juga punya `created_at` dan `updated_at` (tidak digambar supaya diagram ringkas).

## Aturan yang dijaga database

| Aturan | Cara |
| --- | --- |
| NIM, NIDN, email, kode blok unik | `UNIQUE` |
| Format NIM `A12.YYYY.NNNNN` | `CHECK` regex |
| Satu jenis komponen sekali per blok | `UNIQUE (blok_id, jenis)` |
| Blok bukan prasyarat dirinya sendiri | `CHECK (blok_id <> prasyarat_id)` |
| Hanya satu periode aktif | partial unique index `WHERE aktif` |
| Mahasiswa tidak mengambil blok yang sama dua kali di satu periode (KRS-05) | `UNIQUE (mahasiswa_id, blok_id, periode_id)` |
| Data yang sudah dipakai KRS tidak bisa dihapus (A-13) | FK `ON DELETE RESTRICT` dari `krs` |
| Blok yang masih jadi prasyarat tidak bisa dihapus | FK `prasyarat_id ... ON DELETE RESTRICT` |
| Hapus blok ikut menghapus komponen, relasi prasyarat, dan dosen pengampunya | FK `ON DELETE CASCADE` |

Aturan yang melibatkan banyak baris, seperti **total bobot komponen = 100** (F-02), dicek di service backend karena `CHECK` hanya melihat satu baris.
