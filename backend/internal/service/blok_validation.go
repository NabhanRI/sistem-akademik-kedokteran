package service

import (
	"fmt"
	"unicode/utf8"

	"github.com/NabhanRI/sistem-akademik-kedokteran/backend/internal/dto"
	"github.com/NabhanRI/sistem-akademik-kedokteran/backend/internal/model"
)

const (
	KodeBlokMaxLen = 20
	SKSMin         = 1
	SKSMax         = 24 // satu blok tidak boleh melebihi batas KRS per periode
	SemesterMin    = 1
	SemesterMax    = 8
	TotalBobot     = 100

	NilaiMinimumDefault = 60 // A-04
	NilaiMinimumOSCE    = 70 // A-04: OSCE lebih tinggi
)

// ValidateBlokFormat memeriksa bentuk isian (→ 400 VALIDATION_ERROR).
// Error komponen memakai key seperti "komponen[1].bobot" supaya frontend
// tahu baris mana yang salah.
func ValidateBlokFormat(req dto.BlokRequest) map[string]string {
	fields := map[string]string{}

	switch {
	case req.Kode == "":
		fields["kode"] = "wajib diisi"
	case utf8.RuneCountInString(req.Kode) > KodeBlokMaxLen:
		fields["kode"] = fmt.Sprintf("maksimal %d karakter", KodeBlokMaxLen)
	}

	switch {
	case req.Nama == "":
		fields["nama"] = "wajib diisi"
	case utf8.RuneCountInString(req.Nama) > NamaMaxLen:
		fields["nama"] = fmt.Sprintf("maksimal %d karakter", NamaMaxLen)
	}

	if req.SKS < SKSMin || req.SKS > SKSMax {
		fields["sks"] = fmt.Sprintf("harus antara %d dan %d", SKSMin, SKSMax)
	}
	if req.Semester < SemesterMin || req.Semester > SemesterMax {
		fields["semester"] = fmt.Sprintf("harus antara %d dan %d", SemesterMin, SemesterMax)
	}

	if len(req.Komponen) == 0 {
		fields["komponen"] = "minimal 1 komponen penilaian"
	}
	for i, k := range req.Komponen {
		if !model.IsValidJenisKomponen(k.Jenis) {
			fields[fmt.Sprintf("komponen[%d].jenis", i)] = "harus salah satu dari MCQ, PBL, SKILLS_LAB, OSCE"
		}
		if k.Bobot < 1 || k.Bobot > TotalBobot {
			fields[fmt.Sprintf("komponen[%d].bobot", i)] = fmt.Sprintf("harus antara 1 dan %d", TotalBobot)
		}
		if k.NilaiMinimum != nil && (*k.NilaiMinimum < 0 || *k.NilaiMinimum > 100) {
			fields[fmt.Sprintf("komponen[%d].nilai_minimum", i)] = "harus antara 0 dan 100"
		}
	}

	if msg := validateIDList(req.PrasyaratIDs); msg != "" {
		fields["prasyarat_ids"] = msg
	}
	if msg := validateIDList(req.DosenIDs); msg != "" {
		fields["dosen_ids"] = msg
	}

	return fields
}

// ValidateBlokRules memeriksa aturan bisnis F-02 (→ 422).
// Dipanggil SETELAH ValidateBlokFormat lolos.
// blokID = 0 saat create (blok belum punya id), > 0 saat update.
func ValidateBlokRules(req dto.BlokRequest, blokID int64) map[string]string {
	fields := map[string]string{}

	total := 0
	dipakai := map[string]bool{}
	for i, k := range req.Komponen {
		total += k.Bobot
		if dipakai[k.Jenis] {
			fields[fmt.Sprintf("komponen[%d].jenis", i)] = fmt.Sprintf("jenis %s dipakai lebih dari sekali", k.Jenis)
		}
		dipakai[k.Jenis] = true
	}
	if total != TotalBobot {
		fields["komponen"] = fmt.Sprintf("total bobot harus %d, sekarang %d", TotalBobot, total)
	}

	if blokID > 0 {
		for _, id := range req.PrasyaratIDs {
			if id == blokID {
				fields["prasyarat_ids"] = "blok tidak boleh menjadi prasyarat dirinya sendiri"
				break
			}
		}
	}

	return fields
}

// BuildKomponen mengubah request menjadi model dan mengisi default A-04:
// wajib kosong → true; nilai_minimum kosong → 60, khusus OSCE → 70.
func BuildKomponen(items []dto.KomponenRequest) []model.KomponenPenilaian {
	out := make([]model.KomponenPenilaian, 0, len(items))
	for _, k := range items {
		wajib := true
		if k.Wajib != nil {
			wajib = *k.Wajib
		}

		nilaiMin := NilaiMinimumDefault
		if k.Jenis == model.JenisOSCE {
			nilaiMin = NilaiMinimumOSCE
		}
		if k.NilaiMinimum != nil {
			nilaiMin = *k.NilaiMinimum
		}

		out = append(out, model.KomponenPenilaian{
			Jenis:        k.Jenis,
			Bobot:        k.Bobot,
			Wajib:        wajib,
			NilaiMinimum: nilaiMin,
		})
	}
	return out
}

// validateIDList mengembalikan pesan error, atau "" kalau daftar id valid.
// ID dobel ditolak di sini supaya tidak jadi error primary key di DB.
func validateIDList(ids []int64) string {
	seen := map[int64]bool{}
	for _, id := range ids {
		if id < 1 {
			return "berisi id yang tidak valid"
		}
		if seen[id] {
			return "berisi id yang sama lebih dari sekali"
		}
		seen[id] = true
	}
	return ""
}
