package model

import "time"

// Dosen memetakan satu baris tabel dosen (F-03, A-05).
type Dosen struct {
	ID        int64 `gorm:"primaryKey"`
	UserID    *int64
	NIDN      string `gorm:"column:nidn"`
	Nama      string
	Email     string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// TableName memberi tahu GORM nama tabelnya "dosen", bukan "dosens".
func (Dosen) TableName() string { return "dosen" }
