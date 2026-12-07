package repository

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"github.com/NabhanRI/sistem-akademik-kedokteran/backend/internal/dto"
	"github.com/NabhanRI/sistem-akademik-kedokteran/backend/internal/model"
)

var blokUniqueFields = map[string]string{
	"blok_kode_key": "kode",
}

// Nama constraint FK yang menunjuk ke blok dengan ON DELETE RESTRICT.
const (
	fkKRSBlok       = "krs_blok_id_fkey"
	fkPrasyaratBlok = "blok_prasyarat_prasyarat_id_fkey"
)

// BlokDetail: blok beserta seluruh relasinya, untuk GET /blok/:id.
type BlokDetail struct {
	Blok      model.Blok
	Komponen  []model.KomponenPenilaian
	Prasyarat []model.Blok
	Dosen     []model.Dosen
}

type BlokRepository struct {
	db *gorm.DB
}

func NewBlokRepository(db *gorm.DB) *BlokRepository {
	return &BlokRepository{db: db}
}

// Create menyimpan blok, komponen, prasyarat, dan dosen dalam SATU transaksi.
// Kalau salah satu langkah gagal, semua dibatalkan (rollback).
func (r *BlokRepository) Create(ctx context.Context, b *model.Blok, komponen []model.KomponenPenilaian, prasyaratIDs, dosenIDs []int64) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(b).Error; err != nil {
			return translateWriteError(err, blokUniqueFields, "simpan blok")
		}
		return saveBlokRelations(tx, b.ID, komponen, prasyaratIDs, dosenIDs)
	})
}

// Update mengganti data blok dan SEMUA relasinya (PUT = ganti penuh):
// relasi lama dihapus, lalu yang baru di-insert, dalam satu transaksi.
func (r *BlokRepository) Update(ctx context.Context, b *model.Blok, komponen []model.KomponenPenilaian, prasyaratIDs, dosenIDs []int64) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Model(b).Select("kode", "nama", "sks", "semester", "updated_at").Updates(b)
		if res.Error != nil {
			return translateWriteError(res.Error, blokUniqueFields, "ubah blok")
		}
		if res.RowsAffected == 0 {
			return ErrNotFound
		}

		if err := tx.Where("blok_id = ?", b.ID).Delete(&model.KomponenPenilaian{}).Error; err != nil {
			return fmt.Errorf("hapus komponen lama: %w", err)
		}
		if err := tx.Where("blok_id = ?", b.ID).Delete(&model.BlokPrasyarat{}).Error; err != nil {
			return fmt.Errorf("hapus prasyarat lama: %w", err)
		}
		if err := tx.Where("blok_id = ?", b.ID).Delete(&model.BlokDosen{}).Error; err != nil {
			return fmt.Errorf("hapus dosen pengampu lama: %w", err)
		}

		return saveBlokRelations(tx, b.ID, komponen, prasyaratIDs, dosenIDs)
	})
}

// saveBlokRelations meng-insert komponen, prasyarat, dan dosen milik satu blok.
// Menerima tx (bukan r.db) supaya ikut transaksi pemanggilnya.
func saveBlokRelations(tx *gorm.DB, blokID int64, komponen []model.KomponenPenilaian, prasyaratIDs, dosenIDs []int64) error {
	if len(komponen) > 0 {
		for i := range komponen {
			komponen[i].BlokID = blokID
		}
		if err := tx.Create(&komponen).Error; err != nil {
			return fmt.Errorf("simpan komponen: %w", err)
		}
	}

	if len(prasyaratIDs) > 0 {
		rows := make([]model.BlokPrasyarat, 0, len(prasyaratIDs))
		for _, id := range prasyaratIDs {
			rows = append(rows, model.BlokPrasyarat{BlokID: blokID, PrasyaratID: id})
		}
		if err := tx.Create(&rows).Error; err != nil {
			return fmt.Errorf("simpan prasyarat: %w", err)
		}
	}

	if len(dosenIDs) > 0 {
		rows := make([]model.BlokDosen, 0, len(dosenIDs))
		for _, id := range dosenIDs {
			rows = append(rows, model.BlokDosen{BlokID: blokID, DosenID: id})
		}
		if err := tx.Create(&rows).Error; err != nil {
			return fmt.Errorf("simpan dosen pengampu: %w", err)
		}
	}

	return nil
}

// FindDetail mengambil blok dan ketiga relasinya.
func (r *BlokRepository) FindDetail(ctx context.Context, id int64) (BlokDetail, error) {
	db := r.db.WithContext(ctx)
	var d BlokDetail

	err := db.First(&d.Blok, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return BlokDetail{}, ErrNotFound
	}
	if err != nil {
		return BlokDetail{}, fmt.Errorf("cari blok %d: %w", id, err)
	}

	if err := db.Where("blok_id = ?", id).Order("id ASC").Find(&d.Komponen).Error; err != nil {
		return BlokDetail{}, fmt.Errorf("ambil komponen blok %d: %w", id, err)
	}

	err = db.Select("blok.*").
		Joins("JOIN blok_prasyarat bp ON bp.prasyarat_id = blok.id").
		Where("bp.blok_id = ?", id).
		Order("blok.kode ASC").
		Find(&d.Prasyarat).Error
	if err != nil {
		return BlokDetail{}, fmt.Errorf("ambil prasyarat blok %d: %w", id, err)
	}

	err = db.Select("dosen.*").
		Joins("JOIN blok_dosen bd ON bd.dosen_id = dosen.id").
		Where("bd.blok_id = ?", id).
		Order("dosen.nama ASC").
		Find(&d.Dosen).Error
	if err != nil {
		return BlokDetail{}, fmt.Errorf("ambil dosen blok %d: %w", id, err)
	}

	return d, nil
}

// List: satu halaman blok, dengan pencarian kode/nama dan filter semester.
func (r *BlokRepository) List(ctx context.Context, p dto.ListParams, f dto.BlokFilter) ([]model.Blok, int64, error) {
	q := r.db.WithContext(ctx).Model(&model.Blok{})
	if p.Q != "" {
		pola := "%" + escapeLike(p.Q) + "%"
		q = q.Where("(kode ILIKE ? OR nama ILIKE ?)", pola, pola)
	}
	if f.Semester != nil {
		q = q.Where("semester = ?", *f.Semester)
	}
	q = q.Session(&gorm.Session{})

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("hitung blok: %w", err)
	}

	var list []model.Blok
	err := q.Order("kode ASC").Offset(p.Offset()).Limit(p.PageSize).Find(&list).Error
	if err != nil {
		return nil, 0, fmt.Errorf("ambil daftar blok: %w", err)
	}
	return list, total, nil
}

// Delete menghapus blok. Komponen, relasi dosen, dan prasyarat MILIKNYA ikut
// terhapus (CASCADE). Ditolak kalau blok sudah dipakai KRS (A-13) atau
// masih menjadi prasyarat blok lain (RESTRICT).
func (r *BlokRepository) Delete(ctx context.Context, id int64) error {
	res := r.db.WithContext(ctx).Delete(&model.Blok{}, id)
	if res.Error != nil {
		if constraint, ok := foreignKeyConstraint(res.Error); ok {
			if constraint == fkPrasyaratBlok {
				return ErrIsPrasyarat
			}
			return ErrInUse // krs_blok_id_fkey
		}
		return fmt.Errorf("hapus blok %d: %w", id, res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

// CountBlokByIDs dan CountDosenByIDs dipakai service untuk memastikan semua
// id prasyarat/dosen benar-benar ada sebelum menyimpan (→ 422 dengan pesan jelas).
func (r *BlokRepository) CountBlokByIDs(ctx context.Context, ids []int64) (int64, error) {
	return r.countByIDs(ctx, &model.Blok{}, ids)
}

func (r *BlokRepository) CountDosenByIDs(ctx context.Context, ids []int64) (int64, error) {
	return r.countByIDs(ctx, &model.Dosen{}, ids)
}

func (r *BlokRepository) countByIDs(ctx context.Context, m any, ids []int64) (int64, error) {
	if len(ids) == 0 {
		return 0, nil
	}
	var n int64
	if err := r.db.WithContext(ctx).Model(m).Where("id IN ?", ids).Count(&n).Error; err != nil {
		return 0, fmt.Errorf("hitung id: %w", err)
	}
	return n, nil
}
