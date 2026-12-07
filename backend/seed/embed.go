// Package seed menyimpan data dummy untuk development di dalam binary.
package seed

import _ "embed"

// SQL berisi isi seed.sql, dimasukkan saat build.
//
//go:embed seed.sql
var SQL string
