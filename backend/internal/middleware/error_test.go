package middleware

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/NabhanRI/sistem-akademik-kedokteran/backend/internal/apperror"
)

type errorResponse struct {
	Error struct {
		Code    string            `json:"code"`
		Message string            `json:"message"`
		Fields  map[string]string `json:"fields"`
	} `json:"error"`
}

// performRequest membuat router mini berisi ErrorHandler dan satu handler
// yang selalu mengembalikan handlerErr, lalu mengirim request ke sana.
func performRequest(t *testing.T, handlerErr error) (*httptest.ResponseRecorder, errorResponse) {
	t.Helper()
	gin.SetMode(gin.TestMode)

	r := gin.New()
	r.Use(ErrorHandler())
	r.GET("/uji", func(c *gin.Context) {
		_ = c.Error(handlerErr)
	})

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/uji", nil))

	var body errorResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	return w, body
}

func TestErrorHandler_NotFound(t *testing.T) {
	w, body := performRequest(t, apperror.NotFound("mahasiswa tidak ditemukan"))

	assert.Equal(t, http.StatusNotFound, w.Code)
	assert.Equal(t, apperror.CodeNotFound, body.Error.Code)
	assert.Equal(t, "mahasiswa tidak ditemukan", body.Error.Message)
}

func TestErrorHandler_ValidationWithFields(t *testing.T) {
	w, body := performRequest(t, apperror.Validation(map[string]string{
		"nim": "format harus A12.YYYY.NNNNN",
	}))

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Equal(t, apperror.CodeValidation, body.Error.Code)
	assert.Equal(t, "format harus A12.YYYY.NNNNN", body.Error.Fields["nim"])
}

func TestErrorHandler_Conflict(t *testing.T) {
	w, body := performRequest(t, apperror.Conflict("NIM sudah terdaftar", map[string]string{"nim": "sudah dipakai"}))

	assert.Equal(t, http.StatusConflict, w.Code)
	assert.Equal(t, apperror.CodeConflict, body.Error.Code)
}

func TestErrorHandler_BusinessRule(t *testing.T) {
	w, body := performRequest(t, apperror.BusinessRule("KRS-03", "Total SKS melebihi 24"))

	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
	assert.Equal(t, "KRS-03", body.Error.Code)
}

func TestErrorHandler_WrappedAppError(t *testing.T) {
	wrapped := fmt.Errorf("service mahasiswa: %w", apperror.NotFound("mahasiswa tidak ditemukan"))

	w, body := performRequest(t, wrapped)

	assert.Equal(t, http.StatusNotFound, w.Code, "AppError yang dibungkus %w tetap dikenali")
	assert.Equal(t, apperror.CodeNotFound, body.Error.Code)
}

func TestErrorHandler_UnknownErrorHidesDetail(t *testing.T) {
	w, body := performRequest(t, errors.New("koneksi db gagal: password salah untuk user siakad"))

	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.Equal(t, apperror.CodeInternal, body.Error.Code)
	assert.NotContains(t, body.Error.Message, "password", "detail teknis tidak boleh bocor ke client")
}
