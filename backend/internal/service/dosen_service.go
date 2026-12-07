package service

import (
	"context"
	"errors"

	"github.com/NabhanRI/sistem-akademik-kedokteran/backend/internal/apperror"
	"github.com/NabhanRI/sistem-akademik-kedokteran/backend/internal/dto"
	"github.com/NabhanRI/sistem-akademik-kedokteran/backend/internal/model"
	"github.com/NabhanRI/sistem-akademik-kedokteran/backend/internal/repository"
)

// DosenRepository adalah apa yang service butuhkan dari lapisan DB.
// Interface ditulis di sisi pemakai supaya service bisa di-test dengan repo palsu.
type DosenRepository interface {
	Create(ctx context.Context, d *model.Dosen) error
	FindByID(ctx context.Context, id int64) (model.Dosen, error)
	List(ctx context.Context, p dto.ListParams) ([]model.Dosen, int64, error)
	Update(ctx context.Context, d *model.Dosen) error
	Delete(ctx context.Context, id int64) error
}

type DosenService struct {
	repo DosenRepository
}

func NewDosenService(repo DosenRepository) *DosenService {
	return &DosenService{repo: repo}
}

func (s *DosenService) List(ctx context.Context, p dto.ListParams) ([]dto.DosenResponse, dto.Meta, error) {
	list, total, err := s.repo.List(ctx, p)
	if err != nil {
		return nil, dto.Meta{}, mapDosenError(err)
	}
	// make(..., 0, n): slice kosong (bukan nil) supaya JSON-nya [] bukan null.
	data := make([]dto.DosenResponse, 0, len(list))
	for _, d := range list {
		data = append(data, dto.NewDosenResponse(d))
	}
	return data, dto.Meta{Page: p.Page, PageSize: p.PageSize, Total: total}, nil
}

func (s *DosenService) Get(ctx context.Context, id int64) (dto.DosenResponse, error) {
	d, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return dto.DosenResponse{}, mapDosenError(err)
	}
	return dto.NewDosenResponse(d), nil
}

func (s *DosenService) Create(ctx context.Context, req dto.DosenRequest) (dto.DosenResponse, error) {
	req.Normalize()
	if fields := ValidateDosen(req); len(fields) > 0 {
		return dto.DosenResponse{}, apperror.Validation(fields)
	}

	d := model.Dosen{NIDN: req.NIDN, Nama: req.Nama, Email: req.Email}
	if err := s.repo.Create(ctx, &d); err != nil {
		return dto.DosenResponse{}, mapDosenError(err)
	}
	return dto.NewDosenResponse(d), nil
}

func (s *DosenService) Update(ctx context.Context, id int64, req dto.DosenRequest) (dto.DosenResponse, error) {
	req.Normalize()
	if fields := ValidateDosen(req); len(fields) > 0 {
		return dto.DosenResponse{}, apperror.Validation(fields)
	}

	d := model.Dosen{ID: id, NIDN: req.NIDN, Nama: req.Nama, Email: req.Email}
	if err := s.repo.Update(ctx, &d); err != nil {
		return dto.DosenResponse{}, mapDosenError(err)
	}
	// Ambil ulang supaya created_at di response berasal dari DB, bukan nilai kosong.
	return s.Get(ctx, id)
}

func (s *DosenService) Delete(ctx context.Context, id int64) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return mapDosenError(err)
	}
	return nil
}

// mapDosenError mengubah error repository menjadi AppError dengan status HTTP.
func mapDosenError(err error) error {
	var dup *repository.DuplicateError
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return apperror.NotFound("dosen tidak ditemukan")
	case errors.As(err, &dup):
		return apperror.Conflict("data dosen sudah ada", map[string]string{dup.Field: "sudah dipakai dosen lain"})
	default:
		return apperror.Internal(err)
	}
}
