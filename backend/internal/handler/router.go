package handler

import (
	"github.com/gin-gonic/gin"

	"github.com/NabhanRI/sistem-akademik-kedokteran/backend/internal/apperror"
	"github.com/NabhanRI/sistem-akademik-kedokteran/backend/internal/middleware"
)

// NewRouter membuat Gin engine dan mendaftarkan semua route.
func NewRouter(health *HealthHandler, mahasiswa *MahasiswaHandler) *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery(), middleware.ErrorHandler())

	// Route yang tidak ada dibalas 404 dengan format error seragam.
	r.NoRoute(func(c *gin.Context) {
		_ = c.Error(apperror.NotFound("endpoint tidak ditemukan"))
	})

	api := r.Group("/api/v1")
	api.GET("/health", health.Check)

	// Mahasiswa (F-01). Auth dan role dipasang di Fase 5.
	mhs := api.Group("/mahasiswa")
	mhs.GET("", mahasiswa.List)
	mhs.POST("", mahasiswa.Create)
	mhs.GET("/:id", mahasiswa.Get)
	mhs.PUT("/:id", mahasiswa.Update)
	mhs.DELETE("/:id", mahasiswa.Delete)

	return r
}
