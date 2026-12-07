package dto

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParsePagination(t *testing.T) {
	tests := []struct {
		name          string
		page          string
		pageSize      string
		q             string
		want          ListParams
		wantErrFields []string // nama field yang diharapkan error
	}{
		{
			name: "kosong pakai default",
			want: ListParams{Page: 1, PageSize: 20},
		},
		{
			name: "nilai valid dan q di-trim",
			page: "3", pageSize: "10", q: "  budi  ",
			want: ListParams{Page: 3, PageSize: 10, Q: "budi"},
		},
		{
			name:     "page_size lebih dari 100 dibatasi ke 100",
			pageSize: "500",
			want:     ListParams{Page: 1, PageSize: 100},
		},
		{
			name: "bukan angka",
			page: "abc", pageSize: "xyz",
			want:          ListParams{Page: 1, PageSize: 20},
			wantErrFields: []string{"page", "page_size"},
		},
		{
			name: "nol dan negatif",
			page: "0", pageSize: "-5",
			want:          ListParams{Page: 1, PageSize: 20},
			wantErrFields: []string{"page", "page_size"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, fields := ParsePagination(tt.page, tt.pageSize, tt.q)

			assert.Equal(t, tt.want, got)
			assert.Len(t, fields, len(tt.wantErrFields))
			for _, f := range tt.wantErrFields {
				assert.Contains(t, fields, f)
			}
		})
	}
}

func TestListParamsOffset(t *testing.T) {
	assert.Equal(t, 0, ListParams{Page: 1, PageSize: 20}.Offset())
	assert.Equal(t, 40, ListParams{Page: 3, PageSize: 20}.Offset())
}
