package model

import "time"

// Jenis komponen penilaian (A-03). Satu blok boleh memakai sebagian saja.
const (
	JenisMCQ       = "MCQ"
	JenisPBL       = "PBL"
	JenisSkillsLab = "SKILLS_LAB"
	JenisOSCE      = "OSCE"
)

func IsValidJenisKomponen(s string) bool {
	switch s {
	case JenisMCQ, JenisPBL, JenisSkillsLab, JenisOSCE:
		return true
	}
	return false
}

// Blok memetakan tabel blok (F-02).
type Blok struct {
	ID        int64 `gorm:"primaryKey"`
	Kode      string
	Nama      string
	SKS       int `gorm:"column:sks"`
	Semester  int
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (Blok) TableName() string { return "blok" }

// KomponenPenilaian memetakan tabel komponen_penilaian. Satu blok punya 1–4 komponen.
type KomponenPenilaian struct {
	ID           int64 `gorm:"primaryKey"`
	BlokID       int64
	Jenis        string
	Bobot        int
	Wajib        bool
	NilaiMinimum int
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (KomponenPenilaian) TableName() string { return "komponen_penilaian" }

// BlokPrasyarat: baris (blok_id, prasyarat_id) berarti
// "blok_id baru boleh diambil setelah prasyarat_id lulus" (A-02).
type BlokPrasyarat struct {
	BlokID      int64 `gorm:"primaryKey"`
	PrasyaratID int64 `gorm:"primaryKey"`
}

func (BlokPrasyarat) TableName() string { return "blok_prasyarat" }

// BlokDosen: dosen pengampu sebuah blok. Satu blok bisa beberapa dosen (A-06).
type BlokDosen struct {
	BlokID  int64 `gorm:"primaryKey"`
	DosenID int64 `gorm:"primaryKey"`
}

func (BlokDosen) TableName() string { return "blok_dosen" }
