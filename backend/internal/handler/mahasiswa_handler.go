package handler

import (
	"context"
	"maps"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/NabhanRI/sistem-akademik-kedokteran/backend/internal/apperror"
	"github.com/NabhanRI/sistem-akademik-kedokteran/backend/internal/dto"
)

// MahasiswaService itu service yang dibutuhkan handler
type MahasiswaService interface {
	List(ctx context.Context, p dto.ListParams, f dto.MahasiswaFilter) ([]dto.MahasiswaResponse, dto.Meta, error)
	Get(ctx context.Context, id int64) (dto.MahasiswaResponse, error)
	Create(ctx context.Context, req dto.MahasiswaRequest) (dto.MahasiswaResponse, error)
	Update(ctx context.Context, id int64, req dto.MahasiswaRequest) (dto.MahasiswaResponse, error)
	Delete(ctx context.Context, id int64) error
}

type MahasiswaHandler struct {
	svc MahasiswaService
}

func NewMahasiswaHandler(svc MahasiswaService) *MahasiswaHandler {
	return &MahasiswaHandler{svc: svc}
}

// List GET /api/v1/mahasiswa?page=&page_size=&q=&status=&angkatan=
func (h *MahasiswaHandler) List(c *gin.Context) {
	params, fields := dto.ParsePagination(c.Query("page"), c.Query("page_size"), c.Query("q"))
	filter, filterFields := dto.ParseMahasiswaFilter(c.Query("status"), c.Query("angkatan"))
	maps.Copy(fields, filterFields) // gabungkan semua pesan error query jadi satu
	if len(fields) > 0 {
		_ = c.Error(apperror.Validation(fields))
		return
	}

	data, meta, err := h.svc.List(c.Request.Context(), params, filter)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": data, "meta": meta})
}

// Get GET /api/v1/mahasiswa/:id
func (h *MahasiswaHandler) Get(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	data, err := h.svc.Get(c.Request.Context(), id)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": data})
}

// Create POST /api/v1/mahasiswa
func (h *MahasiswaHandler) Create(c *gin.Context) {
	req, ok := bindMahasiswaRequest(c)
	if !ok {
		return
	}

	data, err := h.svc.Create(c.Request.Context(), req)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": data})
}

// Update PUT /api/v1/mahasiswa/:id
func (h *MahasiswaHandler) Update(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	req, ok := bindMahasiswaRequest(c)
	if !ok {
		return
	}

	data, err := h.svc.Update(c.Request.Context(), id, req)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": data})
}

// Delete DELETE /api/v1/mahasiswa/:id
func (h *MahasiswaHandler) Delete(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}

	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		_ = c.Error(err)
		return
	}
	c.Status(http.StatusNoContent) // 204: berhasil, tanpa body
}

// parseID membaca :id dari URL. Jika bukan bilangan bulat positif
// mencatat error 400 dan mengembalikan ok = false
// Dipakai ulang oleh handler Blok dan Dosen (satu package handler)
func parseID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id < 1 {
		_ = c.Error(apperror.BadRequest("id harus bilangan bulat positif"))
		return 0, false
	}
	return id, true
}

// bindMahasiswaRequest membaca body JSON. JSON rusak atau tipe salah
// (mis. angkatan dikirim sebagai teks) → 400 BAD_REQUEST
func bindMahasiswaRequest(c *gin.Context) (dto.MahasiswaRequest, bool) {
	var req dto.MahasiswaRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		appErr := apperror.BadRequest("body harus JSON yang valid")
		appErr.Err = err // simpan error asli untuk debugging, tidak dikirim ke client
		_ = c.Error(appErr)
		return dto.MahasiswaRequest{}, false
	}
	return req, true
}
