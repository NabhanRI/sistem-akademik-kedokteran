package dto

import (
	"strconv"
	"strings"
	"time"

	"github.com/NabhanRI/sistem-akademik-kedokteran/backend/internal/model"
)

// KomponenRequest adalah satu baris komponen di dalam BlokRequest.
// Wajib dan NilaiMinimum berupa pointer supaya "tidak diisi" (nil)
// bisa dibedakan dari false / 0, lalu diisi default di service (A-04).
type KomponenRequest struct {
	Jenis        string `json:"jenis"`
	Bobot        int    `json:"bobot"`
	Wajib        *bool  `json:"wajib"`
	NilaiMinimum *int   `json:"nilai_minimum"`
}

// BlokRequest adalah body POST dan PUT /blok. Satu request berisi blok
// beserta komponen, prasyarat, dan dosen, yang disimpan dalam satu transaksi.
type BlokRequest struct {
	Kode         string            `json:"kode"`
	Nama         string            `json:"nama"`
	SKS          int               `json:"sks"`
	Semester     int               `json:"semester"`
	Komponen     []KomponenRequest `json:"komponen"`
	PrasyaratIDs []int64           `json:"prasyarat_ids"`
	DosenIDs     []int64           `json:"dosen_ids"`
}

// Normalize: buang spasi; kode dan jenis dijadikan huruf besar ("b4.1" → "B4.1").
func (r *BlokRequest) Normalize() {
	r.Kode = strings.ToUpper(strings.TrimSpace(r.Kode))
	r.Nama = strings.TrimSpace(r.Nama)
	for i := range r.Komponen {
		r.Komponen[i].Jenis = strings.ToUpper(strings.TrimSpace(r.Komponen[i].Jenis))
	}
}

// BlokFilter: filter list blok. Semester nil berarti tidak difilter.
type BlokFilter struct {
	Semester *int
}

func ParseBlokFilter(semesterStr string) (BlokFilter, map[string]string) {
	f := BlokFilter{}
	fields := map[string]string{}

	if semesterStr != "" {
		n, err := strconv.Atoi(semesterStr)
		if err != nil || n < 1 || n > 8 {
			fields["semester"] = "harus angka 1 sampai 8"
		} else {
			f.Semester = &n
		}
	}
	return f, fields
}

// BlokResponse dipakai di list (tanpa relasi supaya ringan).
type BlokResponse struct {
	ID        int64     `json:"id"`
	Kode      string    `json:"kode"`
	Nama      string    `json:"nama"`
	SKS       int       `json:"sks"`
	Semester  int       `json:"semester"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type KomponenResponse struct {
	ID           int64  `json:"id"`
	Jenis        string `json:"jenis"`
	Bobot        int    `json:"bobot"`
	Wajib        bool   `json:"wajib"`
	NilaiMinimum int    `json:"nilai_minimum"`
}

// BlokRingkas dan DosenRingkas: cukup identitas, untuk ditampilkan di detail blok.
type BlokRingkas struct {
	ID   int64  `json:"id"`
	Kode string `json:"kode"`
	Nama string `json:"nama"`
}

type DosenRingkas struct {
	ID   int64  `json:"id"`
	NIDN string `json:"nidn"`
	Nama string `json:"nama"`
}

// BlokDetailResponse dipakai di GET /blok/:id, POST, dan PUT.
// BlokResponse di-embed: field-nya ikut muncul di level atas JSON.
type BlokDetailResponse struct {
	BlokResponse
	Komponen  []KomponenResponse `json:"komponen"`
	Prasyarat []BlokRingkas      `json:"prasyarat"`
	Dosen     []DosenRingkas     `json:"dosen"`
}

func NewBlokResponse(b model.Blok) BlokResponse {
	return BlokResponse{
		ID:        b.ID,
		Kode:      b.Kode,
		Nama:      b.Nama,
		SKS:       b.SKS,
		Semester:  b.Semester,
		CreatedAt: b.CreatedAt,
		UpdatedAt: b.UpdatedAt,
	}
}

func NewBlokDetailResponse(b model.Blok, komponen []model.KomponenPenilaian, prasyarat []model.Blok, dosen []model.Dosen) BlokDetailResponse {
	res := BlokDetailResponse{
		BlokResponse: NewBlokResponse(b),
		// make(..., 0, n): slice kosong, bukan nil, supaya JSON-nya [] bukan null.
		Komponen:  make([]KomponenResponse, 0, len(komponen)),
		Prasyarat: make([]BlokRingkas, 0, len(prasyarat)),
		Dosen:     make([]DosenRingkas, 0, len(dosen)),
	}
	for _, k := range komponen {
		res.Komponen = append(res.Komponen, KomponenResponse{
			ID: k.ID, Jenis: k.Jenis, Bobot: k.Bobot, Wajib: k.Wajib, NilaiMinimum: k.NilaiMinimum,
		})
	}
	for _, p := range prasyarat {
		res.Prasyarat = append(res.Prasyarat, BlokRingkas{ID: p.ID, Kode: p.Kode, Nama: p.Nama})
	}
	for _, d := range dosen {
		res.Dosen = append(res.Dosen, DosenRingkas{ID: d.ID, NIDN: d.NIDN, Nama: d.Nama})
	}
	return res
}
