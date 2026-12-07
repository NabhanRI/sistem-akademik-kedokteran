package service

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/NabhanRI/sistem-akademik-kedokteran/backend/internal/dto"
)

// validDosenRequest mengembalikan request yang lolos semua validasi.
// Tiap kasus test mengubah SATU field saja dari sini.
func validDosenRequest() dto.DosenRequest {
	return dto.DosenRequest{
		NIDN:  "0699999901",
		Nama:  "dr. Uji Dosen",
		Email: "uji.dosen@example.test",
	}
}

func TestValidateDosen(t *testing.T) {
	t.Run("request valid tidak punya error", func(t *testing.T) {
		assert.Empty(t, ValidateDosen(validDosenRequest()))
	})

	t.Run("nama tepat 100 karakter masih valid", func(t *testing.T) {
		req := validDosenRequest()
		req.Nama = strings.Repeat("a", NamaMaxLen)
		assert.Empty(t, ValidateDosen(req))
	})

	tests := []struct {
		name      string
		ubah      func(r *dto.DosenRequest)
		wantField string
		wantPesan string
	}{
		{"nidn kosong", func(r *dto.DosenRequest) { r.NIDN = "" }, "nidn", "wajib diisi"},
		{"nidn 9 digit", func(r *dto.DosenRequest) { r.NIDN = "069999990" }, "nidn", "10 digit"},
		{"nidn 11 digit", func(r *dto.DosenRequest) { r.NIDN = "06999999011" }, "nidn", "10 digit"},
		{"nidn mengandung huruf", func(r *dto.DosenRequest) { r.NIDN = "06999999AB" }, "nidn", "10 digit"},
		{"nama kosong", func(r *dto.DosenRequest) { r.Nama = "" }, "nama", "wajib diisi"},
		{"nama 101 karakter", func(r *dto.DosenRequest) { r.Nama = strings.Repeat("a", NamaMaxLen+1) }, "nama", "maksimal 100"},
		{"email kosong", func(r *dto.DosenRequest) { r.Email = "" }, "email", "tidak valid"},
		{"email tanpa @", func(r *dto.DosenRequest) { r.Email = "uji.example.test" }, "email", "tidak valid"},
		{"email dengan nama tampilan", func(r *dto.DosenRequest) { r.Email = "Uji <uji@example.test>" }, "email", "tidak valid"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := validDosenRequest()
			tt.ubah(&req)

			fields := ValidateDosen(req)

			assert.Contains(t, fields[tt.wantField], tt.wantPesan)
			assert.Len(t, fields, 1, "hanya field yang diubah yang boleh error")
		})
	}
}
