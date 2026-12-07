package handler

import (
	"context"
	"maps"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/NabhanRI/sistem-akademik-kedokteran/backend/internal/apperror"
	"github.com/NabhanRI/sistem-akademik-kedokteran/backend/internal/dto"
)

type BlokService interface {
	List(ctx context.Context, p dto.ListParams, f dto.BlokFilter) ([]dto.BlokResponse, dto.Meta, error)
	Get(ctx context.Context, id int64) (dto.BlokDetailResponse, error)
	Create(ctx context.Context, req dto.BlokRequest) (dto.BlokDetailResponse, error)
	Update(ctx context.Context, id int64, req dto.BlokRequest) (dto.BlokDetailResponse, error)
	Delete(ctx context.Context, id int64) error
}

type BlokHandler struct {
	svc BlokService
}

func NewBlokHandler(svc BlokService) *BlokHandler {
	return &BlokHandler{svc: svc}
}

func (h *BlokHandler) List(c *gin.Context) {
	p, fields := dto.ParsePagination(c.Query("page"), c.Query("page_size"), c.Query("q"))
	f, filterFields := dto.ParseBlokFilter(c.Query("semester"))
	maps.Copy(fields, filterFields)
	if len(fields) > 0 {
		_ = c.Error(apperror.Validation(fields))
		return
	}

	data, meta, err := h.svc.List(c.Request.Context(), p, f)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": data, "meta": meta})
}

func (h *BlokHandler) Get(c *gin.Context) {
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

func (h *BlokHandler) Create(c *gin.Context) {
	req, ok := bindBlokRequest(c)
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

func (h *BlokHandler) Update(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	req, ok := bindBlokRequest(c)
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

func (h *BlokHandler) Delete(c *gin.Context) {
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

func bindBlokRequest(c *gin.Context) (dto.BlokRequest, bool) {
	var req dto.BlokRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		appErr := apperror.BadRequest("body harus JSON yang valid")
		appErr.Err = err
		_ = c.Error(appErr)
		return req, false
	}
	return req, true
}
