package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadReadsMySQLPasswordFromFile(t *testing.T) {
	t.Setenv("MYSQL_PASSWORD", "")
	t.Setenv("MYSQL_PASSWORD_FILE", "")
	if err := os.Unsetenv("MYSQL_PASSWORD"); err != nil {
		t.Fatal(err)
	}
	if err := os.Unsetenv("MYSQL_PASSWORD_FILE"); err != nil {
		t.Fatal(err)
	}

	passwordFile := filepath.Join(t.TempDir(), "mysql-password")
	if err := os.WriteFile(passwordFile, []byte("vault-value\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MYSQL_PASSWORD_FILE", passwordFile)

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.MySQL.Password != "vault-value" {
		t.Fatalf("password = %q, want %q", cfg.MySQL.Password, "vault-value")
	}
}

func TestLoadRequiresMySQLPassword(t *testing.T) {
	t.Setenv("MYSQL_PASSWORD", "")
	t.Setenv("MYSQL_PASSWORD_FILE", "")
	if err := os.Unsetenv("MYSQL_PASSWORD"); err != nil {
		t.Fatal(err)
	}
	if err := os.Unsetenv("MYSQL_PASSWORD_FILE"); err != nil {
		t.Fatal(err)
	}

	if _, err := Load(); err == nil {
		t.Fatal("Load() succeeded without a MySQL password")
	}
}

func TestLoadRejectsMultipleMySQLPasswordSources(t *testing.T) {
	t.Setenv("MYSQL_PASSWORD", "environment-value")
	t.Setenv("MYSQL_PASSWORD_FILE", "/unused/path")

	if _, err := Load(); err == nil {
		t.Fatal("Load() succeeded with both MySQL password sources set")
	}
}
