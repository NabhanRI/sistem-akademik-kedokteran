package dto

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParseBlokFilter(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantSem   *int
		wantError bool
	}{
		{"kosong berarti tanpa filter", "", nil, false},
		{"semester 1 valid", "1", intPtr(1), false},
		{"semester 8 valid", "8", intPtr(8), false},
		{"semester 0 ditolak", "0", nil, true},
		{"semester 9 ditolak", "9", nil, true},
		{"bukan angka ditolak", "lima", nil, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, fields := ParseBlokFilter(tt.input)

			assert.Equal(t, tt.wantSem, f.Semester)
			if tt.wantError {
				assert.Contains(t, fields, "semester")
			} else {
				assert.Empty(t, fields)
			}
		})
	}
}

func TestBlokRequestNormalize(t *testing.T) {
	req := BlokRequest{
		Kode:     "  b4.1 ",
		Nama:     " Reproduksi ",
		Komponen: []KomponenRequest{{Jenis: " osce "}, {Jenis: "skills_lab"}},
	}

	req.Normalize()

	assert.Equal(t, "B4.1", req.Kode)
	assert.Equal(t, "Reproduksi", req.Nama)
	assert.Equal(t, "OSCE", req.Komponen[0].Jenis)
	assert.Equal(t, "SKILLS_LAB", req.Komponen[1].Jenis)
}

func intPtr(n int) *int { return &n }
