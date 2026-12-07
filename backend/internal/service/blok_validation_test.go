package service

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/NabhanRI/sistem-akademik-kedokteran/backend/internal/dto"
	"github.com/NabhanRI/sistem-akademik-kedokteran/backend/internal/model"
)

// validBlokRequest: blok dengan 3 komponen, total bobot tepat 100.
func validBlokRequest() dto.BlokRequest {
	return dto.BlokRequest{
		Kode:     "B9.1",
		Nama:     "Blok Uji",
		SKS:      6,
		Semester: 7,
		Komponen: []dto.KomponenRequest{
			{Jenis: model.JenisMCQ, Bobot: 40},
			{Jenis: model.JenisPBL, Bobot: 30},
			{Jenis: model.JenisOSCE, Bobot: 30},
		},
		PrasyaratIDs: []int64{1},
		DosenIDs:     []int64{1},
	}
}

func TestValidateBlokFormat(t *testing.T) {
	t.Run("request valid tidak punya error", func(t *testing.T) {
		assert.Empty(t, ValidateBlokFormat(validBlokRequest()))
	})

	tests := []struct {
		name      string
		ubah      func(r *dto.BlokRequest)
		wantField string
		wantPesan string
	}{
		{"kode kosong", func(r *dto.BlokRequest) { r.Kode = "" }, "kode", "wajib diisi"},
		{"kode 21 karakter", func(r *dto.BlokRequest) { r.Kode = strings.Repeat("B", 21) }, "kode", "maksimal 20"},
		{"nama kosong", func(r *dto.BlokRequest) { r.Nama = "" }, "nama", "wajib diisi"},
		{"sks 0", func(r *dto.BlokRequest) { r.SKS = 0 }, "sks", "antara 1 dan 24"},
		{"sks 25", func(r *dto.BlokRequest) { r.SKS = 25 }, "sks", "antara 1 dan 24"},
		{"semester 0", func(r *dto.BlokRequest) { r.Semester = 0 }, "semester", "antara 1 dan 8"},
		{"semester 9", func(r *dto.BlokRequest) { r.Semester = 9 }, "semester", "antara 1 dan 8"},
		{"tanpa komponen", func(r *dto.BlokRequest) { r.Komponen = nil }, "komponen", "minimal 1"},
		{"jenis tidak dikenal", func(r *dto.BlokRequest) { r.Komponen[0].Jenis = "UTS" }, "komponen[0].jenis", "salah satu dari"},
		{"bobot 0", func(r *dto.BlokRequest) { r.Komponen[1].Bobot = 0 }, "komponen[1].bobot", "antara 1 dan 100"},
		{"bobot 101", func(r *dto.BlokRequest) { r.Komponen[1].Bobot = 101 }, "komponen[1].bobot", "antara 1 dan 100"},
		{"nilai minimum 101", func(r *dto.BlokRequest) { r.Komponen[2].NilaiMinimum = ptr(101) }, "komponen[2].nilai_minimum", "antara 0 dan 100"},
		{"prasyarat id 0", func(r *dto.BlokRequest) { r.PrasyaratIDs = []int64{0} }, "prasyarat_ids", "tidak valid"},
		{"prasyarat id dobel", func(r *dto.BlokRequest) { r.PrasyaratIDs = []int64{1, 1} }, "prasyarat_ids", "lebih dari sekali"},
		{"dosen id dobel", func(r *dto.BlokRequest) { r.DosenIDs = []int64{2, 2} }, "dosen_ids", "lebih dari sekali"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := validBlokRequest()
			tt.ubah(&req)

			fields := ValidateBlokFormat(req)

			assert.Contains(t, fields[tt.wantField], tt.wantPesan)
			assert.Len(t, fields, 1, "hanya field yang diubah yang boleh error")
		})
	}
}

// TestValidateBlokRules adalah unit test bobot yang diminta PLAN Fase 3.
func TestValidateBlokRules(t *testing.T) {
	tests := []struct {
		name      string
		ubah      func(r *dto.BlokRequest)
		blokID    int64
		wantField string // "" berarti harus valid
		wantPesan string
	}{
		{"total bobot tepat 100", func(r *dto.BlokRequest) {}, 5, "", ""},
		{"total bobot kurang (90)", func(r *dto.BlokRequest) { r.Komponen[0].Bobot = 30 }, 5, "komponen", "sekarang 90"},
		{"total bobot lebih (110)", func(r *dto.BlokRequest) { r.Komponen[0].Bobot = 50 }, 5, "komponen", "sekarang 110"},
		{"jenis dobel", func(r *dto.BlokRequest) { r.Komponen[2].Jenis = model.JenisMCQ }, 5, "komponen[2].jenis", "lebih dari sekali"},
		{"prasyarat diri sendiri saat update", func(r *dto.BlokRequest) { r.PrasyaratIDs = []int64{5} }, 5, "prasyarat_ids", "dirinya sendiri"},
		{"saat create (id 0) prasyarat tidak dicek", func(r *dto.BlokRequest) {}, 0, "", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := validBlokRequest()
			tt.ubah(&req)

			fields := ValidateBlokRules(req, tt.blokID)

			if tt.wantField == "" {
				assert.Empty(t, fields)
				return
			}
			assert.Contains(t, fields[tt.wantField], tt.wantPesan)
			assert.Len(t, fields, 1)
		})
	}
}

func TestBuildKomponen(t *testing.T) {
	items := []dto.KomponenRequest{
		{Jenis: model.JenisMCQ, Bobot: 40},                                           // semua default
		{Jenis: model.JenisOSCE, Bobot: 30},                                          // default OSCE
		{Jenis: model.JenisPBL, Bobot: 30, Wajib: ptr(false), NilaiMinimum: ptr(55)}, // diisi manual
	}

	got := BuildKomponen(items)

	assert.Len(t, got, 3)
	assert.True(t, got[0].Wajib, "wajib kosong → default true")
	assert.Equal(t, 60, got[0].NilaiMinimum, "nilai minimum default 60")
	assert.Equal(t, 70, got[1].NilaiMinimum, "OSCE default 70")
	assert.False(t, got[2].Wajib, "false dari request harus tetap false")
	assert.Equal(t, 55, got[2].NilaiMinimum, "nilai dari request tidak ditimpa default")
}

// ptr membuat pointer dari nilai apa pun: ptr(101) → *int, ptr(false) → *bool.
func ptr[T any](v T) *T { return &v }
