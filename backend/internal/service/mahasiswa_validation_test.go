package service

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/NabhanRI/sistem-akademik-kedokteran/backend/internal/dto"
)

// validRequest mengembalikan request yang lolos semua validasi
// Setiap kasus uji mengubah satu bagian saja dari request ini
func validRequest() dto.MahasiswaRequest {
	return dto.MahasiswaRequest{
		NIM:      "A12.2024.00001",
		Nama:     "Budi Uji",
		Email:    "budi.uji@example.test",
		Angkatan: 2024,
		Status:   "aktif",
	}
}

func TestValidateMahasiswa(t *testing.T) {
	tests := []struct {
		name      string
		ubah      func(r *dto.MahasiswaRequest)
		wantField string // field yang diharapkan error; "" = harus valid
		wantPesan string // potongan pesan yang diharapkan
	}{
		{"semua valid", func(r *dto.MahasiswaRequest) {}, "", ""},
		{"nim kosong", func(r *dto.MahasiswaRequest) { r.NIM = "" }, "nim", "wajib diisi"},
		{"tahun nim beda dengan angkatan", func(r *dto.MahasiswaRequest) { r.NIM = "A12.2023.00001" }, "nim", "harus sama dengan angkatan"},
		{"nim digit kurang", func(r *dto.MahasiswaRequest) { r.NIM = "A12.2024.0001" }, "nim", "format harus"},
		{"prefix bukan A12", func(r *dto.MahasiswaRequest) { r.NIM = "A11.2024.00001" }, "nim", "format harus"},
		{"nim tanpa titik", func(r *dto.MahasiswaRequest) { r.NIM = "A12202400001" }, "nim", "format harus"},
		{"nama kosong", func(r *dto.MahasiswaRequest) { r.Nama = "" }, "nama", "wajib diisi"},
		{"nama lebih dari 100 karakter", func(r *dto.MahasiswaRequest) { r.Nama = strings.Repeat("a", 101) }, "nama", "maksimal"},
		{"email bukan format email", func(r *dto.MahasiswaRequest) { r.Email = "bukan-email" }, "email", "tidak valid"},
		{"email dengan nama tampilan", func(r *dto.MahasiswaRequest) { r.Email = "Budi <budi@example.test>" }, "email", "tidak valid"},
		{"angkatan di bawah rentang", func(r *dto.MahasiswaRequest) { r.Angkatan = 1999 }, "angkatan", "antara"},
		{"angkatan di atas rentang", func(r *dto.MahasiswaRequest) { r.Angkatan = 2101 }, "angkatan", "antara"},
		{"status kosong", func(r *dto.MahasiswaRequest) { r.Status = "" }, "status", "wajib diisi"},
		{"status tidak dikenal", func(r *dto.MahasiswaRequest) { r.Status = "libur" }, "status", "salah satu dari"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := validRequest()
			tt.ubah(&req)

			fields := ValidateMahasiswa(req)

			if tt.wantField == "" {
				assert.Empty(t, fields)
				return
			}
			assert.Contains(t, fields[tt.wantField], tt.wantPesan)
			// Hanya satu field yang salah, jadi hanya satu pesan yang boleh muncul
			assert.Len(t, fields, 1)
		})
	}
}
