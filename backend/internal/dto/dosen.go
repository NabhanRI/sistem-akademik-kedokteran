package dto

import (
	"strings"
	"time"

	"github.com/NabhanRI/sistem-akademik-kedokteran/backend/internal/model"
)

// DosenRequest adalah body JSON untuk POST dan PUT /dosen.
// Tidak ada user_id di sini, jadi client tidak bisa mengisinya (mencegah mass assignment).
type DosenRequest struct {
	NIDN  string `json:"nidn"`
	Nama  string `json:"nama"`
	Email string `json:"email"`
}

// Normalize merapikan input sebelum divalidasi: buang spasi, email huruf kecil.
func (r *DosenRequest) Normalize() {
	r.NIDN = strings.TrimSpace(r.NIDN)
	r.Nama = strings.TrimSpace(r.Nama)
	r.Email = strings.ToLower(strings.TrimSpace(r.Email))
}

// DosenResponse adalah bentuk data dosen yang dikirim ke client.
type DosenResponse struct {
	ID        int64     `json:"id"`
	NIDN      string    `json:"nidn"`
	Nama      string    `json:"nama"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// NewDosenResponse mengubah model (data DB) menjadi response (data API).
func NewDosenResponse(d model.Dosen) DosenResponse {
	return DosenResponse{
		ID:        d.ID,
		NIDN:      d.NIDN,
		Nama:      d.Nama,
		Email:     d.Email,
		CreatedAt: d.CreatedAt,
		UpdatedAt: d.UpdatedAt,
	}
}
