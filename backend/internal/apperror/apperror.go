package apperror

import (
	"errors"
	"net/http"
)

// Kode error yang dikirim ke client.
const (
	CodeValidation   = "VALIDATION_ERROR"
	CodeBadRequest   = "BAD_REQUEST"
	CodeUnauthorized = "UNAUTHORIZED"
	CodeForbidden    = "FORBIDDEN"
	CodeNotFound     = "NOT_FOUND"
	CodeConflict     = "CONFLICT"
	CodeInternal     = "INTERNAL_ERROR"
)

// AppError adalah error yang tahu harus dibalas dengan status HTTP apa.
type AppError struct {
	Status  int               // status HTTP, mis. 404
	Code    string            // kode untuk client, mis. "NOT_FOUND"
	Message string            // pesan yang aman ditampilkan ke user
	Fields  map[string]string // pesan error per field (opsional)
	Err     error             // error asli untuk log (tidak dikirim ke client)
}

// Error membuat AppError memenuhi interface error bawaan Go.
func (e *AppError) Error() string {
	if e.Err != nil {
		return e.Message + ": " + e.Err.Error()
	}
	return e.Message
}

// Unwrap membuat errors.Is / errors.As bisa melihat error asli di dalamnya.
func (e *AppError) Unwrap() error {
	return e.Err
}

// Validation: input tidak lolos format (400), dengan pesan per field.
func Validation(fields map[string]string) *AppError {
	return &AppError{Status: http.StatusBadRequest, Code: CodeValidation, Message: "Input tidak valid", Fields: fields}
}

// BadRequest: JSON rusak atau parameter tidak bisa dibaca (400).
func BadRequest(message string) *AppError {
	return &AppError{Status: http.StatusBadRequest, Code: CodeBadRequest, Message: message}
}

// Unauthorized: token tidak ada, salah, atau kedaluwarsa (401).
func Unauthorized(message string) *AppError {
	return &AppError{Status: http.StatusUnauthorized, Code: CodeUnauthorized, Message: message}
}

// Forbidden: role atau kepemilikan data tidak sesuai (403).
func Forbidden(message string) *AppError {
	return &AppError{Status: http.StatusForbidden, Code: CodeForbidden, Message: message}
}

// NotFound: data tidak ditemukan (404).
func NotFound(message string) *AppError {
	return &AppError{Status: http.StatusNotFound, Code: CodeNotFound, Message: message}
}

// Conflict: duplikat atau data masih dipakai (409). fields boleh nil.
func Conflict(message string, fields map[string]string) *AppError {
	return &AppError{Status: http.StatusConflict, Code: CodeConflict, Message: message, Fields: fields}
}

// BusinessRule: lolos format tapi melanggar aturan bisnis (422).
// code diisi kode aturan, mis. "KRS-03", supaya frontend tahu alasannya.
func BusinessRule(code, message string) *AppError {
	return &AppError{Status: http.StatusUnprocessableEntity, Code: code, Message: message}
}

// Internal: error tak terduga (500). Pesan ke client dibuat umum.
func Internal(err error) *AppError {
	return &AppError{Status: http.StatusInternalServerError, Code: CodeInternal, Message: "Terjadi kesalahan pada server", Err: err}
}

// As mencari *AppError di dalam err (termasuk yang sudah dibungkus %w).
func As(err error) (*AppError, bool) {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr, true
	}
	return nil, false
}
