package database

import (
	"errors"
	"fmt"
	"log/slog"

	"github.com/golang-migrate/migrate/v4"
	// Blank import: mendaftarkan driver "pgx5" ke golang-migrate.
	_ "github.com/golang-migrate/migrate/v4/database/pgx/v5"
	"github.com/golang-migrate/migrate/v4/source/iofs"

	"github.com/NabhanRI/sistem-akademik-kedokteran/backend/internal/config"
	"github.com/NabhanRI/sistem-akademik-kedokteran/backend/migrations"
)

// RunMigrations menjalankan semua migration yang belum diterapkan.
// Aman dipanggil setiap start: migration yang sudah jalan tidak diulang.
// Memakai koneksi sendiri (lewat URL), karena m.Close() menutup koneksinya.
func RunMigrations(cfg *config.Config) error {
	src, err := iofs.New(migrations.FS, ".")
	if err != nil {
		return fmt.Errorf("baca file migration: %w", err)
	}

	m, err := migrate.NewWithSourceInstance("iofs", src, cfg.DatabaseURL())
	if err != nil {
		return fmt.Errorf("siapkan migration: %w", err)
	}
	defer func() {
		srcErr, dbErr := m.Close()
		if srcErr != nil {
			slog.Error("gagal menutup sumber migration", "error", srcErr)
		}
		if dbErr != nil {
			slog.Error("gagal menutup koneksi migration", "error", dbErr)
		}
	}()

	if err := m.Up(); err != nil {
		if errors.Is(err, migrate.ErrNoChange) {
			slog.Info("migration: tidak ada migration baru")
			return nil
		}
		return fmt.Errorf("jalankan migration: %w", err)
	}

	version, dirty, err := m.Version()
	if err != nil {
		return fmt.Errorf("baca versi migration: %w", err)
	}
	slog.Info("migration selesai", "version", version, "dirty", dirty)

	return nil
}
