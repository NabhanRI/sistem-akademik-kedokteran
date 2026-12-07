package service

import (
	"fmt"
	"net/mail"
	"regexp"
	"unicode/utf8"

	"github.com/NabhanRI/sistem-akademik-kedokteran/backend/internal/dto"
)

// NIDN (Nomor Induk Dosen Nasional) terdiri dari 10 digit angka.
var nidnPattern = regexp.MustCompile(`^\d{10}$`)

// ValidateDosen memeriksa format request dosen.
// Map kosong berarti valid; isinya pesan error per field.
// Fungsi murni (tanpa DB) supaya bisa di-unit-test.
func ValidateDosen(req dto.DosenRequest) map[string]string {
	fields := map[string]string{}

	switch {
	case req.NIDN == "":
		fields["nidn"] = "wajib diisi"
	case !nidnPattern.MatchString(req.NIDN):
		fields["nidn"] = "harus 10 digit angka"
	}

	switch {
	case req.Nama == "":
		fields["nama"] = "wajib diisi"
	case utf8.RuneCountInString(req.Nama) > NamaMaxLen:
		fields["nama"] = fmt.Sprintf("maksimal %d karakter", NamaMaxLen)
	}

	if addr, err := mail.ParseAddress(req.Email); err != nil || addr.Address != req.Email {
		fields["email"] = "format email tidak valid"
	}

	return fields
}
