package database

import (
	"context"
	"fmt"
	"log/slog"

	"gorm.io/gorm"

	"github.com/NabhanRI/sistem-akademik-kedokteran/backend/seed"
)

// Seed mengisi data dummy jika database masih kosong.
// Tanda "kosong" = tabel periode_akademik belum berisi baris.
func Seed(ctx context.Context, db *gorm.DB) error {
	var count int64
	if err := db.WithContext(ctx).Table("periode_akademik").Count(&count).Error; err != nil {
		return fmt.Errorf("cek data seed: %w", err)
	}
	if count > 0 {
		slog.Info("seed dilewati (data sudah ada)")
		return nil
	}

	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return tx.Exec(seed.SQL).Error
	})
	if err != nil {
		return fmt.Errorf("jalankan seed: %w", err)
	}

	slog.Info("seed selesai")
	return nil
}
