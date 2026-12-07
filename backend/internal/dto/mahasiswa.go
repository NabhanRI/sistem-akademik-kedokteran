package dto

import (
	"strconv"
	"strings"
	"time"

	"github.com/NabhanRI/sistem-akademik-kedokteran/backend/internal/model"
)

// MahasiswaRequest adalah body JSON untuk POST dan PUT /mahasiswa.
type MahasiswaRequest struct {
	NIM      string `json:"nim"`
	Nama     string `json:"nama"`
	Email    string `json:"email"`
	Angkatan int    `json:"angkatan"`
	Status   string `json:"status"`
}

// Normalize membersihkan input sebelum divalidasi:
// spasi di awal/akhir dibuang, email dijadikan huruf kecil.
func (r *MahasiswaRequest) Normalize() {
	r.NIM = strings.TrimSpace(r.NIM)
	r.Nama = strings.TrimSpace(r.Nama)
	r.Email = strings.ToLower(strings.TrimSpace(r.Email))
	r.Status = strings.TrimSpace(r.Status)
}

// MahasiswaFilter berisi filter opsional untuk list mahasiswa.
type MahasiswaFilter struct {
	Status   string // "" artinya tidak difilter
	Angkatan *int   // nil artinya tidak difilter
}

// ParseMahasiswaFilter membaca filter status dan angkatan dari query string.
func ParseMahasiswaFilter(statusStr, angkatanStr string) (MahasiswaFilter, map[string]string) {
	f := MahasiswaFilter{}
	fields := map[string]string{}

	if statusStr != "" {
		if model.IsValidStatusMahasiswa(statusStr) {
			f.Status = statusStr
		} else {
			fields["status"] = "harus salah satu dari aktif, cuti, lulus, dropout"
		}
	}

	if angkatanStr != "" {
		n, err := strconv.Atoi(angkatanStr)
		if err != nil {
			fields["angkatan"] = "harus berupa angka tahun"
		} else {
			f.Angkatan = &n
		}
	}

	return f, fields
}

// MahasiswaResponse adalah bentuk data mahasiswa yang dikirim ke client.
type MahasiswaResponse struct {
	ID        int64     `json:"id"`
	NIM       string    `json:"nim"`
	Nama      string    `json:"nama"`
	Email     string    `json:"email"`
	Angkatan  int       `json:"angkatan"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// NewMahasiswaResponse mengubah model (bentuk DB) menjadi response (bentuk API).
func NewMahasiswaResponse(m model.Mahasiswa) MahasiswaResponse {
	return MahasiswaResponse{
		ID:        m.ID,
		NIM:       m.NIM,
		Nama:      m.Nama,
		Email:     m.Email,
		Angkatan:  m.Angkatan,
		Status:    m.Status,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
	}
}
