package service

import (
	"context"
	"errors"

	"github.com/NabhanRI/sistem-akademik-kedokteran/backend/internal/apperror"
	"github.com/NabhanRI/sistem-akademik-kedokteran/backend/internal/dto"
	"github.com/NabhanRI/sistem-akademik-kedokteran/backend/internal/model"
	"github.com/NabhanRI/sistem-akademik-kedokteran/backend/internal/repository"
)

// KodeAturanBlok dikirim sebagai "code" pada error 422 blok (PRD F-02).
const KodeAturanBlok = "F-02"

type BlokRepository interface {
	Create(ctx context.Context, b *model.Blok, komponen []model.KomponenPenilaian, prasyaratIDs, dosenIDs []int64) error
	Update(ctx context.Context, b *model.Blok, komponen []model.KomponenPenilaian, prasyaratIDs, dosenIDs []int64) error
	FindDetail(ctx context.Context, id int64) (repository.BlokDetail, error)
	List(ctx context.Context, p dto.ListParams, f dto.BlokFilter) ([]model.Blok, int64, error)
	Delete(ctx context.Context, id int64) error
	CountBlokByIDs(ctx context.Context, ids []int64) (int64, error)
	CountDosenByIDs(ctx context.Context, ids []int64) (int64, error)
}

type BlokService struct {
	repo BlokRepository
}

func NewBlokService(repo BlokRepository) *BlokService {
	return &BlokService{repo: repo}
}

func (s *BlokService) List(ctx context.Context, p dto.ListParams, f dto.BlokFilter) ([]dto.BlokResponse, dto.Meta, error) {
	list, total, err := s.repo.List(ctx, p, f)
	if err != nil {
		return nil, dto.Meta{}, mapBlokError(err)
	}
	data := make([]dto.BlokResponse, 0, len(list))
	for _, b := range list {
		data = append(data, dto.NewBlokResponse(b))
	}
	return data, dto.Meta{Page: p.Page, PageSize: p.PageSize, Total: total}, nil
}

func (s *BlokService) Get(ctx context.Context, id int64) (dto.BlokDetailResponse, error) {
	d, err := s.repo.FindDetail(ctx, id)
	if err != nil {
		return dto.BlokDetailResponse{}, mapBlokError(err)
	}
	return dto.NewBlokDetailResponse(d.Blok, d.Komponen, d.Prasyarat, d.Dosen), nil
}

func (s *BlokService) Create(ctx context.Context, req dto.BlokRequest) (dto.BlokDetailResponse, error) {
	b, komponen, err := s.prepare(ctx, req, 0)
	if err != nil {
		return dto.BlokDetailResponse{}, err
	}
	if err := s.repo.Create(ctx, &b, komponen, req.PrasyaratIDs, req.DosenIDs); err != nil {
		return dto.BlokDetailResponse{}, mapBlokError(err)
	}
	return s.Get(ctx, b.ID)
}

func (s *BlokService) Update(ctx context.Context, id int64, req dto.BlokRequest) (dto.BlokDetailResponse, error) {
	b, komponen, err := s.prepare(ctx, req, id)
	if err != nil {
		return dto.BlokDetailResponse{}, err
	}
	if err := s.repo.Update(ctx, &b, komponen, req.PrasyaratIDs, req.DosenIDs); err != nil {
		return dto.BlokDetailResponse{}, mapBlokError(err)
	}
	return s.Get(ctx, id)
}

func (s *BlokService) Delete(ctx context.Context, id int64) error {
	if err := s.repo.Delete(ctx, id); err != nil {
		return mapBlokError(err)
	}
	return nil
}

// prepare menjalankan semua pemeriksaan sebelum menyimpan, berurutan:
//  1. Normalize
//  2. format       → 400 VALIDATION_ERROR
//  3. aturan bisnis + id prasyarat/dosen harus ada → 422 F-02
//
// lalu mengubah request menjadi model (dengan default komponen A-04).
func (s *BlokService) prepare(ctx context.Context, req dto.BlokRequest, blokID int64) (model.Blok, []model.KomponenPenilaian, error) {
	req.Normalize()
	if fields := ValidateBlokFormat(req); len(fields) > 0 {
		return model.Blok{}, nil, apperror.Validation(fields)
	}

	fields := ValidateBlokRules(req, blokID)
	if err := s.checkReferences(ctx, req, fields); err != nil {
		return model.Blok{}, nil, err
	}
	if len(fields) > 0 {
		appErr := apperror.BusinessRule(KodeAturanBlok, "Data blok melanggar aturan")
		appErr.Fields = fields
		return model.Blok{}, nil, appErr
	}

	b := model.Blok{ID: blokID, Kode: req.Kode, Nama: req.Nama, SKS: req.SKS, Semester: req.Semester}
	return b, BuildKomponen(req.Komponen), nil
}

// checkReferences memastikan semua id prasyarat dan dosen ada di DB.
// Hasilnya ditambahkan ke map fields (map dikirim "by reference" di Go).
func (s *BlokService) checkReferences(ctx context.Context, req dto.BlokRequest, fields map[string]string) error {
	// Kalau prasyarat sudah error (mis. menunjuk diri sendiri), tidak perlu dicek lagi.
	if _, sudahError := fields["prasyarat_ids"]; !sudahError && len(req.PrasyaratIDs) > 0 {
		n, err := s.repo.CountBlokByIDs(ctx, req.PrasyaratIDs)
		if err != nil {
			return apperror.Internal(err)
		}
		if n != int64(len(req.PrasyaratIDs)) {
			fields["prasyarat_ids"] = "ada blok prasyarat yang tidak ditemukan"
		}
	}

	if len(req.DosenIDs) > 0 {
		n, err := s.repo.CountDosenByIDs(ctx, req.DosenIDs)
		if err != nil {
			return apperror.Internal(err)
		}
		if n != int64(len(req.DosenIDs)) {
			fields["dosen_ids"] = "ada dosen yang tidak ditemukan"
		}
	}
	return nil
}

func mapBlokError(err error) error {
	var dup *repository.DuplicateError
	switch {
	case errors.Is(err, repository.ErrNotFound):
		return apperror.NotFound("blok tidak ditemukan")
	case errors.As(err, &dup):
		return apperror.Conflict("data blok sudah ada", map[string]string{dup.Field: "sudah dipakai blok lain"})
	case errors.Is(err, repository.ErrInUse):
		return apperror.Conflict("blok sudah dipakai di KRS sehingga tidak bisa dihapus", nil)
	case errors.Is(err, repository.ErrIsPrasyarat):
		return apperror.Conflict("blok masih menjadi prasyarat blok lain sehingga tidak bisa dihapus", nil)
	default:
		return apperror.Internal(err)
	}
}
