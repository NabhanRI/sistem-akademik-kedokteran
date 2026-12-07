package repository

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

	"github.com/NabhanRI/sistem-akademik-kedokteran/backend/internal/dto"
	"github.com/NabhanRI/sistem-akademik-kedokteran/backend/internal/model"
)

// Nama constraint UNIQUE di Postgres → nama field di JSON.
var dosenUniqueFields = map[string]string{
	"dosen_nidn_key":  "nidn",
	"dosen_email_key": "email",
}

// DosenRepository berisi query tabel dosen saja, tanpa aturan bisnis.
type DosenRepository struct {
	db *gorm.DB
}

func NewDosenRepository(db *gorm.DB) *DosenRepository {
	return &DosenRepository{db: db}
}

func (r *DosenRepository) Create(ctx context.Context, d *model.Dosen) error {
	if err := r.db.WithContext(ctx).Create(d).Error; err != nil {
		return translateWriteError(err, dosenUniqueFields, "simpan dosen")
	}
	return nil
}

func (r *DosenRepository) FindByID(ctx context.Context, id int64) (model.Dosen, error) {
	var d model.Dosen
	err := r.db.WithContext(ctx).First(&d, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return model.Dosen{}, ErrNotFound
	}
	if err != nil {
		return model.Dosen{}, fmt.Errorf("cari dosen %d: %w", id, err)
	}
	return d, nil
}

// List mengembalikan satu halaman dosen dan total seluruh baris yang cocok.
func (r *DosenRepository) List(ctx context.Context, p dto.ListParams) ([]model.Dosen, int64, error) {
	q := r.db.WithContext(ctx).Model(&model.Dosen{})
	if p.Q != "" {
		pola := "%" + escapeLike(p.Q) + "%"
		q = q.Where("(nama ILIKE ? OR nidn ILIKE ?)", pola, pola)
	}
	// Session membuat q aman dipakai dua kali (Count lalu Find).
	q = q.Session(&gorm.Session{})

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("hitung dosen: %w", err)
	}

	var list []model.Dosen
	err := q.Order("nama ASC, id ASC").Offset(p.Offset()).Limit(p.PageSize).Find(&list).Error
	if err != nil {
		return nil, 0, fmt.Errorf("ambil daftar dosen: %w", err)
	}
	return list, total, nil
}

func (r *DosenRepository) Update(ctx context.Context, d *model.Dosen) error {
	res := r.db.WithContext(ctx).Model(d).
		Select("nidn", "nama", "email", "updated_at").
		Updates(d)
	if res.Error != nil {
		return translateWriteError(res.Error, dosenUniqueFields, "ubah dosen")
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

// Delete menghapus dosen. Relasi di blok_dosen ikut terhapus (ON DELETE CASCADE),
// jadi tidak ada kasus 409 untuk dosen.
func (r *DosenRepository) Delete(ctx context.Context, id int64) error {
	res := r.db.WithContext(ctx).Delete(&model.Dosen{}, id)
	if res.Error != nil {
		return fmt.Errorf("hapus dosen %d: %w", id, res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}
