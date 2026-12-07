package middleware

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/NabhanRI/sistem-akademik-kedokteran/backend/internal/apperror"
)

// errorBody adalah isi field "error" pada respons JSON.
type errorBody struct {
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Fields  map[string]string `json:"fields,omitempty"`
}

// ErrorHandler mengubah error yang dicatat handler lewat c.Error(err)
// menjadi respons JSON seragam: {"error": {"code", "message", "fields"}}.
func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next() // jalankan handler dulu, baru periksa hasilnya

		if len(c.Errors) == 0 {
			return
		}
		err := c.Errors.Last().Err

		appErr, ok := apperror.As(err)
		if !ok {
			appErr = apperror.Internal(err) // error tak dikenal → 500
		}

		if appErr.Status >= http.StatusInternalServerError {
			slog.Error("request gagal", "method", c.Request.Method, "path", c.Request.URL.Path, "error", err)
		}

		if c.Writer.Written() {
			return // handler sudah menulis respons, jangan tulis dua kali
		}
		c.JSON(appErr.Status, gin.H{"error": errorBody{
			Code:    appErr.Code,
			Message: appErr.Message,
			Fields:  appErr.Fields,
		}})
	}
}
