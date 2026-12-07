package repository

import (
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
)

// Error umum yang dikembalikan repository.
// Service yang menerjemahkannya ke status HTTP (404, 409, ...).
var (
	ErrNotFound    = errors.New("data tidak ditemukan")
	ErrInUse       = errors.New("data masih dipakai oleh data lain")
	ErrIsPrasyarat = errors.New("blok masih menjadi prasyarat blok lain")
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

// foreignKeyConstraint mengembalikan nama constraint FK yang dilanggar,
// supaya pemanggil bisa membedakan "dipakai KRS" dan "jadi prasyarat".
func foreignKeyConstraint(err error) (string, bool) {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == pgForeignKeyViolation {
		return pgErr.ConstraintName, true
	}
	return "", false
}

// translateWriteError mengubah pelanggaran UNIQUE menjadi DuplicateError
// dengan nama field (→ 409); error lain dibungkus dengan op supaya mudah dilacak.
// uniqueFields: peta nama constraint Postgres → nama field JSON.
func translateWriteError(err error, uniqueFields map[string]string, op string) error {
	if constraint, ok := uniqueViolationConstraint(err); ok {
		field, known := uniqueFields[constraint]
		if !known {
			field = constraint
		}
		return &DuplicateError{Field: field}
	}
	return fmt.Errorf("%s: %w", op, err)
}
