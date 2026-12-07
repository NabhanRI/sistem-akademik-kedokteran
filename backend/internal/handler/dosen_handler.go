package handler

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/NabhanRI/sistem-akademik-kedokteran/backend/internal/apperror"
	"github.com/NabhanRI/sistem-akademik-kedokteran/backend/internal/dto"
)

type DosenService interface {
	List(ctx context.Context, p dto.ListParams) ([]dto.DosenResponse, dto.Meta, error)
	Get(ctx context.Context, id int64) (dto.DosenResponse, error)
	Create(ctx context.Context, req dto.DosenRequest) (dto.DosenResponse, error)
	Update(ctx context.Context, id int64, req dto.DosenRequest) (dto.DosenResponse, error)
	Delete(ctx context.Context, id int64) error
}

// DosenHandler hanya mengurus HTTP: baca request, panggil service, tulis response.
type DosenHandler struct {
	svc DosenService
}

func NewDosenHandler(svc DosenService) *DosenHandler {
	return &DosenHandler{svc: svc}
}

func (h *DosenHandler) List(c *gin.Context) {
	p, fields := dto.ParsePagination(c.Query("page"), c.Query("page_size"), c.Query("q"))
	if len(fields) > 0 {
		_ = c.Error(apperror.Validation(fields))
		return
	}

	data, meta, err := h.svc.List(c.Request.Context(), p)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": data, "meta": meta})
}

func (h *DosenHandler) Get(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	res, err := h.svc.Get(c.Request.Context(), id)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": res})
}

func (h *DosenHandler) Create(c *gin.Context) {
	req, ok := bindDosenRequest(c)
	if !ok {
		return
	}
	res, err := h.svc.Create(c.Request.Context(), req)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"data": res})
}

func (h *DosenHandler) Update(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	req, ok := bindDosenRequest(c)
	if !ok {
		return
	}
	res, err := h.svc.Update(c.Request.Context(), id, req)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": res})
}

func (h *DosenHandler) Delete(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	if err := h.svc.Delete(c.Request.Context(), id); err != nil {
		_ = c.Error(err)
		return
	}
	c.Status(http.StatusNoContent)
}

// bindDosenRequest membaca body JSON; kalau rusak, kirim 400.
func bindDosenRequest(c *gin.Context) (dto.DosenRequest, bool) {
	var req dto.DosenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		appErr := apperror.BadRequest("body harus JSON yang valid")
		appErr.Err = err
		_ = c.Error(appErr)
		return req, false
	}
	return req, true
}
