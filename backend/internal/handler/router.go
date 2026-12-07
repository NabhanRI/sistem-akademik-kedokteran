package handler

import "github.com/gin-gonic/gin"

// NewRouter membuat Gin engine dan mendaftarkan semua route.
func NewRouter(health *HealthHandler) *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery())

	api := r.Group("/api/v1")
	api.GET("/health", health.Check)

	return r
}
