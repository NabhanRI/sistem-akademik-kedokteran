package service

import (
	"fmt"
	"net/mail"
	"regexp"
	"strconv"
	"unicode/utf8"

	"github.com/NabhanRI/sistem-akademik-kedokteran/backend/internal/dto"
	"github.com/NabhanRI/sistem-akademik-kedokteran/backend/internal/model"
)

// KodeProdi mengikuti spesifikasi soal (contoh NIM: A12.2024.00001)
const KodeProdi = "A12"

const (
	AngkatanMin = 2000
	AngkatanMax = 2100
	NamaMaxLen  = 100
)

// nimPattern mencocokkan A12.YYYY.NNNNN
// Tanda kurung (\d{4}) adalah "grup tangkap": tahunnya bisa diambil
// untuk dibandingkan dengan angkatan (asumsi A-12)
var nimPattern = regexp.MustCompile(`^` + regexp.QuoteMeta(KodeProdi) + `\.(\d{4})\.\d{5}$`)

// ValidateMahasiswa memeriksa request yang sudah di-Normalize
// Mengembalikan pesan error per field; map kosong berarti valid
// Fungsi murni: tidak menyentuh database, jadi mudah di-unit-test
func ValidateMahasiswa(req dto.MahasiswaRequest) map[string]string {
	fields := map[string]string{}

	angkatanValid := req.Angkatan >= AngkatanMin && req.Angkatan <= AngkatanMax
	if !angkatanValid {
		fields["angkatan"] = fmt.Sprintf("harus antara %d dan %d", AngkatanMin, AngkatanMax)
	}

	if req.NIM == "" {
		fields["nim"] = "wajib diisi"
	} else if match := nimPattern.FindStringSubmatch(req.NIM); match == nil {
		fields["nim"] = fmt.Sprintf("format harus %s.YYYY.NNNNN, contoh %s.2024.00001", KodeProdi, KodeProdi)
	} else if angkatanValid && match[1] != strconv.Itoa(req.Angkatan) {
		fields["nim"] = fmt.Sprintf("tahun pada NIM (%s) harus sama dengan angkatan (%d)", match[1], req.Angkatan)
	}

	if req.Nama == "" {
		fields["nama"] = "wajib diisi"
	} else if utf8.RuneCountInString(req.Nama) > NamaMaxLen {
		fields["nama"] = fmt.Sprintf("maksimal %d karakter", NamaMaxLen)
	}

	if req.Email == "" {
		fields["email"] = "wajib diisi"
	} else if addr, err := mail.ParseAddress(req.Email); err != nil || addr.Address != req.Email {
		fields["email"] = "format email tidak valid"
	}

	if req.Status == "" {
		fields["status"] = "wajib diisi"
	} else if !model.IsValidStatusMahasiswa(req.Status) {
		fields["status"] = "harus salah satu dari aktif, cuti, lulus, dropout"
	}

	return fields
}
