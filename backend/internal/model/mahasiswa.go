package model

import "time"

// Nilai status yang sah, sama dengan CHECK di tabel mahasiswa.
const (
	StatusAktif   = "aktif"
	StatusCuti    = "cuti"
	StatusLulus   = "lulus"
	StatusDropout = "dropout"
)

// IsValidStatusMahasiswa mengecek apakah s salah satu status yang sah.
func IsValidStatusMahasiswa(s string) bool {
	switch s {
	case StatusAktif, StatusCuti, StatusLulus, StatusDropout:
		return true
	}
	return false
}

// Mahasiswa memetakan satu baris tabel mahasiswa.
type Mahasiswa struct {
	ID        int64  `gorm:"primaryKey"`
	UserID    *int64 // boleh NULL, diisi saat akun login dibuat (Fase 5)
	NIM       string `gorm:"column:nim"`
	Nama      string
	Email     string
	Angkatan  int
	Status    string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// TableName memberi tahu GORM nama tabelnya.
// Tanpa ini GORM menebak "mahasiswas" (bentuk jamak bahasa Inggris).
func (Mahasiswa) TableName() string {
	return "mahasiswa"
}
