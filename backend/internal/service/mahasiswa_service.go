package service

import (
	"context"
	"errors"

	"github.com/NabhanRI/sistem-akademik-kedokteran/backend/internal/apperror"
	"github.com/NabhanRI/sistem-akademik-kedokteran/backend/internal/dto"
	"github.com/NabhanRI/sistem-akademik-kedokteran/backend/internal/model"
	"github.com/NabhanRI/sistem-akademik-kedokteran/backend/internal/repository"
)

// MahasiswaRepository adalah kemampuan yang dibutuhkan service dari repository
type MahasiswaRepository interface {
	Create(ctx context.Context, m *model.Mahasiswa) error
	FindByID(ctx context.Context, id int64) (*model.Mahasiswa, error)
	List(ctx context.Context, p dto.ListParams, f dto.MahasiswaFilter) ([]model.Mahasiswa, int64, error)
	Update(ctx context.Context, m *model.Mahasiswa) error
	Delete(ctx context.Context, id int64) error
}

// MahasiswaService berisi aturan bisnis mahasiswa
type MahasiswaService struct {
	repo MahasiswaRepository
}

func NewMahasiswaService(repo MahasiswaRepository) *MahasiswaService {
	return &MahasiswaService{repo: repo}
}

// List mengambil satu halaman mahasiswa beserta meta pagination
func (s *MahasiswaService) List(ctx context.Context, p dto.ListParams, f dto.MahasiswaFilter) ([]dto.MahasiswaResponse, dto.Meta, error) {
	list, total, err := s.repo.List(ctx, p, f)
	if err != nil {
		return nil, dto.Meta{}, mapMahasiswaError(err)
	}

	// make(..., 0, n): slice kosong (bukan nil) supaya JSON-nya [] bukan null
	resp := make([]dto.MahasiswaResponse, 0, len(list))
	for _, m := range list {
		resp = append(resp, dto.NewMahasiswaResponse(m))
	}
	return resp, dto.Meta{Page: p.Page, PageSize: p.PageSize, Total: total}, nil
}

// Get mengambil satu mahasiswa berdasarkan id.
func (s *MahasiswaService) Get(ctx context.Context, id int64) (dto.MahasiswaResponse, error) {
	m, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return dto.MahasiswaResponse{}, mapMahasiswaError(err)
	}
	return dto.NewMahasiswaResponse(*m), nil
}

// Create memvalidasi lalu menyimpan mahasiswa baru. Status kosong → "aktif"
func (s *MahasiswaService) Create(ctx context.Context, req dto.MahasiswaRequest) (dto.MahasiswaResponse, error) {
	req.Normalize()
	if req.Status == "" {
		req.Status = model.StatusAktif
	}
	if fields := ValidateMahasiswa(req); len(fields) > 0 {
		return dto.MahasiswaResponse{}, apperror.Validation(fields)
	}

	m := model.Mahasiswa{
		NIM:      req.NIM,
		Nama:     req.Nama,
		Email:    req.Email,
		Angkatan: req.Angkatan,
		Status:   req.Status,
	}
	if err := s.repo.Create(ctx, &m); err != nil {
		return dto.MahasiswaResponse{}, mapMahasiswaError(err)
	}
	return dto.NewMahasiswaResponse(m), nil
}

// Update mengganti seluruh data mahasiswa (PUT = ganti penuh, status wajib)
func (s *MahasiswaService) Update(ctx context.Context, id int64, req dto.MahasiswaRequest) (dto.MahasiswaResponse, error) {
	req.Normalize()
	if fields := ValidateMahasiswa(req); len(fields) > 0 {
		return dto.MahasiswaResponse{}, apperror.Validation(fields)
	}

	m := model.Mahasiswa{
		ID:       id,
		NIM:      req.NIM,
		Nama:     req.Nama,
		Email:    req.Email,
		Angkatan: req.Angkatan,
		Status:   req.Status,
	}
	if err := s.repo.Update(ctx, &m); err != nil {
		return dto.MahasiswaResponse{}, mapMahasiswaError(err)
	}

	// Ambil ulang supaya created_at dan updated_at di respons sesuai isi DB
	return s.Get(ctx, id)
}

// Delete menghapus mahasiswa yang belum punya KRS (A-13)
func (s *MahasiswaService) Delete(ctx context.Context, id int64) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return mapMahasiswaError(err)
	}
	return nil
}

// mapMahasiswaError menerjemahkan error repository ke AppError (status HTTP)
func mapMahasiswaError(err error) error {
	var dup *repository.DuplicateError
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return apperror.NotFound("mahasiswa tidak ditemukan")
	case errors.As(err, &dup):
		return apperror.Conflict("data mahasiswa sudah ada", map[string]string{
			dup.Field: "sudah dipakai mahasiswa lain",
		})
	case errors.Is(err, repository.ErrInUse):
		return apperror.Conflict("mahasiswa sudah memiliki KRS sehingga tidak bisa dihapus", nil)
	default:
		return apperror.Internal(err) // 500; error asli tetap dicatat di log oleh middleware
	}
}
