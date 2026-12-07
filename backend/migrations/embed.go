// Package migrations menyimpan file SQL migration di dalam binary Go.
package migrations

import "embed"

// FS berisi semua file *.sql di folder ini, dimasukkan saat build.
//
//go:embed *.sql
var FS embed.FS
