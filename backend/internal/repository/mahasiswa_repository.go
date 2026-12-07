package repository

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"gorm.io/gorm"

	"github.com/NabhanRI/sistem-akademik-kedokteran/backend/internal/dto"
	"github.com/NabhanRI/sistem-akademik-kedokteran/backend/internal/model"
)

// Nama constraint UNIQUE di migration 000001 → nama field JSON.
// Postgres memberi nama otomatis <tabel>_<kolom>_key untuk kolom UNIQUE.
var mahasiswaUniqueFields = map[string]string{
	"mahasiswa_nim_key":   "nim",
	"mahasiswa_email_key": "email",
}

// MahasiswaRepository berisi semua query ke tabel mahasiswa.
type MahasiswaRepository struct {
	db *gorm.DB
}

func NewMahasiswaRepository(db *gorm.DB) *MahasiswaRepository {
	return &MahasiswaRepository{db: db}
}

// Create menyimpan mahasiswa baru. Setelah berhasil, m.ID dan
// m.CreatedAt terisi otomatis oleh GORM.
func (r *MahasiswaRepository) Create(ctx context.Context, m *model.Mahasiswa) error {
	if err := r.db.WithContext(ctx).Create(m).Error; err != nil {
		return translateMahasiswaWriteError(err, "simpan mahasiswa")
	}
	return nil
}

// FindByID mengambil satu mahasiswa. ErrNotFound jika id tidak ada.
func (r *MahasiswaRepository) FindByID(ctx context.Context, id int64) (*model.Mahasiswa, error) {
	var m model.Mahasiswa
	err := r.db.WithContext(ctx).First(&m, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("cari mahasiswa id %d: %w", id, err)
	}
	return &m, nil
}

// List mengambil satu halaman mahasiswa beserta total semua baris
// yang cocok dengan filter (untuk meta.total).
func (r *MahasiswaRepository) List(ctx context.Context, p dto.ListParams, f dto.MahasiswaFilter) ([]model.Mahasiswa, int64, error) {
	q := r.db.WithContext(ctx).Model(&model.Mahasiswa{})

	if p.Q != "" {
		pola := "%" + escapeLike(p.Q) + "%"
		q = q.Where("(nama ILIKE ? OR nim ILIKE ?)", pola, pola)
	}
	if f.Status != "" {
		q = q.Where("status = ?", f.Status)
	}
	if f.Angkatan != nil {
		q = q.Where("angkatan = ?", *f.Angkatan)
	}

	// Session membuat q aman dipakai dua kali (untuk Count lalu Find).
	q = q.Session(&gorm.Session{})

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("hitung mahasiswa: %w", err)
	}

	var list []model.Mahasiswa
	err := q.Order("nim ASC").Offset(p.Offset()).Limit(p.PageSize).Find(&list).Error
	if err != nil {
		return nil, 0, fmt.Errorf("ambil daftar mahasiswa: %w", err)
	}
	return list, total, nil
}

// Update mengganti semua field yang boleh diubah (PUT = ganti penuh).
// m.ID menentukan baris mana yang diubah. ErrNotFound jika id tidak ada.
func (r *MahasiswaRepository) Update(ctx context.Context, m *model.Mahasiswa) error {
	res := r.db.WithContext(ctx).Model(m).
		Select("nim", "nama", "email", "angkatan", "status", "updated_at").
		Updates(m)
	if res.Error != nil {
		return translateMahasiswaWriteError(res.Error, "ubah mahasiswa")
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

// Delete menghapus mahasiswa. ErrInUse jika sudah punya KRS (A-13),
// ErrNotFound jika id tidak ada.
func (r *MahasiswaRepository) Delete(ctx context.Context, id int64) error {
	res := r.db.WithContext(ctx).Delete(&model.Mahasiswa{}, id)
	if res.Error != nil {
		if isForeignKeyViolation(res.Error) {
			return ErrInUse
		}
		return fmt.Errorf("hapus mahasiswa id %d: %w", id, res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

// translateMahasiswaWriteError mengubah pelanggaran UNIQUE menjadi
// DuplicateError dengan nama field; error lain dibungkus apa adanya.
func translateMahasiswaWriteError(err error, op string) error {
	if constraint, ok := uniqueViolationConstraint(err); ok {
		field, known := mahasiswaUniqueFields[constraint]
		if !known {
			field = constraint
		}
		return &DuplicateError{Field: field}
	}
	return fmt.Errorf("%s: %w", op, err)
}

// likeEscaper membuat %, _, dan \ dari input user dibaca sebagai huruf biasa,
// bukan wildcard. Contoh: cari "50%" tidak berarti "semua yang diawali 50".
var likeEscaper = strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)

func escapeLike(s string) string {
	return likeEscaper.Replace(s)
}
