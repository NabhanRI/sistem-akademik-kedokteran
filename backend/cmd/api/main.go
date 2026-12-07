package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/NabhanRI/sistem-akademik-kedokteran/backend/internal/config"
	"github.com/NabhanRI/sistem-akademik-kedokteran/backend/internal/database"
	"github.com/NabhanRI/sistem-akademik-kedokteran/backend/internal/handler"
	"github.com/NabhanRI/sistem-akademik-kedokteran/backend/internal/repository"
	"github.com/NabhanRI/sistem-akademik-kedokteran/backend/internal/service"
)

func main() {
	if err := run(); err != nil {
		slog.Error("aplikasi berhenti karena error", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	gin.SetMode(cfg.GinMode)

	// ctx otomatis batal saat menerima Ctrl+C atau SIGTERM (docker stop).
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := database.Connect(ctx, cfg)
	if err != nil {
		return err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("ambil koneksi sql: %w", err)
	}
	defer func() {
		if err := sqlDB.Close(); err != nil {
			slog.Error("gagal menutup koneksi database", "error", err)
		}
	}()

	if err := database.RunMigrations(cfg); err != nil {
		return err
	}

	if cfg.SeedData {
		if err := database.Seed(ctx, db); err != nil {
			return err
		}
	}

	healthHandler := handler.NewHealthHandler(sqlDB)

	// Susun lapisan dari bawah ke atas: repository → service → handler.
	mahasiswaRepo := repository.NewMahasiswaRepository(db)
	mahasiswaService := service.NewMahasiswaService(mahasiswaRepo)
	mahasiswaHandler := handler.NewMahasiswaHandler(mahasiswaService)

	dosenRepo := repository.NewDosenRepository(db)
	dosenService := service.NewDosenService(dosenRepo)
	dosenHandler := handler.NewDosenHandler(dosenService)

	blokRepo := repository.NewBlokRepository(db)
	blokService := service.NewBlokService(blokRepo)
	blokHandler := handler.NewBlokHandler(blokService)

	router := handler.NewRouter(healthHandler, mahasiswaHandler, dosenHandler, blokHandler)

	srv := &http.Server{
		Addr:              ":" + cfg.AppPort,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	// Jalankan server di goroutine supaya main bisa menunggu sinyal berhenti.
	errCh := make(chan error, 1)
	go func() {
		slog.Info("server berjalan", "port", cfg.AppPort)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	select {
	case err := <-errCh:
		return fmt.Errorf("server error: %w", err)
	case <-ctx.Done():
		slog.Info("sinyal berhenti diterima, mematikan server...")
	}

	// Beri waktu 10 detik untuk menyelesaikan request yang sedang berjalan.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown server: %w", err)
	}

	slog.Info("server berhenti dengan rapi")
	return nil
}
