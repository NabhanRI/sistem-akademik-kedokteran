package handler

import (
	"github.com/gin-gonic/gin"

	"github.com/NabhanRI/sistem-akademik-kedokteran/backend/internal/apperror"
	"github.com/NabhanRI/sistem-akademik-kedokteran/backend/internal/middleware"
)

// NewRouter membuat Gin engine dan mendaftarkan semua route.
func NewRouter(health *HealthHandler) *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery(), middleware.ErrorHandler())

	// Route yang tidak ada dibalas 404 dengan format error seragam.
	r.NoRoute(func(c *gin.Context) {
		_ = c.Error(apperror.NotFound("endpoint tidak ditemukan"))
	})

	api := r.Group("/api/v1")
	api.GET("/health", health.Check)

	return r
}