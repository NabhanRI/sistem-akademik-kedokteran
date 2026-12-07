package config

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoad_Success(t *testing.T) {
	t.Setenv("DB_HOST", "localhost")
	t.Setenv("DB_USER", "siakad")
	t.Setenv("DB_PASSWORD", "rahasia")
	t.Setenv("DB_NAME", "siakad_fk")
	t.Setenv("APP_PORT", "")
	t.Setenv("DB_PORT", "")
	t.Setenv("SEED_DATA", "")

	cfg, err := Load()

	require.NoError(t, err)
	assert.Equal(t, "localhost", cfg.DBHost)
	assert.Equal(t, "8080", cfg.AppPort, "APP_PORT kosong harus pakai default")
	assert.Equal(t, "5432", cfg.DBPort, "DB_PORT kosong harus pakai default")
	assert.Equal(t, "disable", cfg.DBSSLMode)
	assert.True(t, cfg.SeedData, "SEED_DATA kosong harus default true")
}

func TestLoad_MissingRequired(t *testing.T) {
	t.Setenv("DB_HOST", "")
	t.Setenv("DB_USER", "")
	t.Setenv("DB_PASSWORD", "")
	t.Setenv("DB_NAME", "")

	cfg, err := Load()

	require.Error(t, err)
	assert.Nil(t, cfg)
	assert.Contains(t, err.Error(), "DB_HOST")
	assert.Contains(t, err.Error(), "DB_PASSWORD")
}

func TestDSN(t *testing.T) {
	cfg := &Config{
		DBHost: "db", DBPort: "5432", DBUser: "u", DBPassword: "p", DBName: "n", DBSSLMode: "disable",
	}

	assert.Equal(t, "host=db port=5432 user=u password=p dbname=n sslmode=disable", cfg.DSN())
}

func TestDatabaseURL_EscapesPassword(t *testing.T) {
	cfg := &Config{
		DBHost: "db", DBPort: "5432", DBUser: "siakad",
		DBPassword: "p@ss:w/rd", DBName: "siakad_fk", DBSSLMode: "disable",
	}

	u, err := url.Parse(cfg.DatabaseURL())
	require.NoError(t, err)

	password, _ := u.User.Password()
	assert.Equal(t, "pgx5", u.Scheme)
	assert.Equal(t, "p@ss:w/rd", password, "password dengan karakter khusus harus utuh")
	assert.Equal(t, "db:5432", u.Host)
	assert.Equal(t, "/siakad_fk", u.Path)
	assert.Equal(t, "disable", u.Query().Get("sslmode"))
}
