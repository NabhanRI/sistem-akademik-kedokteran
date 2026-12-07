package dto

import (
	"strconv"
	"strings"
)

const (
	DefaultPage     = 1
	DefaultPageSize = 20
	MaxPageSize     = 100
)

// ListParams adalah parameter umum untuk semua endpoint list.
type ListParams struct {
	Page     int
	PageSize int
	Q        string // kata kunci pencarian
}

// Offset menghitung berapa baris yang dilewati untuk halaman ini.
// Contoh: page 3, page_size 20 → lewati 40 baris pertama.
func (p ListParams) Offset() int {
	return (p.Page - 1) * p.PageSize
}

// Meta dikirim di respons list: {"data": [...], "meta": {...}}.
type Meta struct {
	Page     int   `json:"page"`
	PageSize int   `json:"page_size"`
	Total    int64 `json:"total"`
}

// ParsePagination membaca page, page_size, dan q dari query string.
// Mengembalikan pesan error per field; map kosong berarti semua valid.
// Parameternya string biasa (bukan gin.Context) supaya mudah di-unit-test.
func ParsePagination(pageStr, pageSizeStr, q string) (ListParams, map[string]string) {
	p := ListParams{
		Page:     DefaultPage,
		PageSize: DefaultPageSize,
		Q:        strings.TrimSpace(q),
	}
	fields := map[string]string{}

	if pageStr != "" {
		n, err := strconv.Atoi(pageStr)
		if err != nil || n < 1 {
			fields["page"] = "harus bilangan bulat minimal 1"
		} else {
			p.Page = n
		}
	}

	if pageSizeStr != "" {
		n, err := strconv.Atoi(pageSizeStr)
		if err != nil || n < 1 {
			fields["page_size"] = "harus bilangan bulat minimal 1"
		} else {
			p.PageSize = min(n, MaxPageSize) // lebih dari 100 dibatasi ke 100
		}
	}

	return p, fields
}
