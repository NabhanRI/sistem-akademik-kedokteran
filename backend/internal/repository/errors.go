package repository

import (
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
)

// Error umum yang dikembalikan repository.
// Service yang menerjemahkannya ke status HTTP (404, 409, ...).
var (
	ErrNotFound = errors.New("data tidak ditemukan")
	ErrInUse    = errors.New("data masih dipakai oleh data lain")
)

// DuplicateError berarti ada nilai yang melanggar constraint UNIQUE.
// Field berisi nama field JSON yang bentrok, mis. "nim" atau "email".
type DuplicateError struct {
	Field string
}

func (e *DuplicateError) Error() string {
	return fmt.Sprintf("nilai %s sudah dipakai", e.Field)
}

// Kode error Postgres (SQLSTATE) yang kita tangani.
const (
	pgUniqueViolation     = "23505"
	pgForeignKeyViolation = "23503"
)

// uniqueViolationConstraint mengecek apakah err adalah pelanggaran UNIQUE.
// Jika ya, mengembalikan nama constraint-nya, mis. "mahasiswa_nim_key".
func uniqueViolationConstraint(err error) (string, bool) {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == pgUniqueViolation {
		return pgErr.ConstraintName, true
	}
	return "", false
}

// isForeignKeyViolation mengecek apakah err adalah pelanggaran foreign key,
// mis. menghapus mahasiswa yang masih dipakai tabel krs (ON DELETE RESTRICT).
func isForeignKeyViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == pgForeignKeyViolation
}

// translateWriteError menerjemahkan error dari INSERT/UPDATE.
// Unique violation yang dikenal → *DuplicateError (nanti jadi 409),
// selain itu dibungkus dengan konteks supaya mudah dilacak di log.
func translateWriteError(err error, uniqueFields map[string]string, entitas string) error {
	if constraint, ok := uniqueViolationConstraint(err); ok {
		if field, ok := uniqueFields[constraint]; ok {
			return &DuplicateError{Field: field}
		}
	}
	return fmt.Errorf("simpan %s: %w", entitas, err)
}
