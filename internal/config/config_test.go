package config

import (
	"os"
	"testing"
)

func TestLoadDefaults(t *testing.T) {
	// Clear env variables
	os.Unsetenv("PORT")
	os.Unsetenv("DB_DSN")
	os.Unsetenv("JWT_SECRET")

	cfg := Load()

	if cfg.Port != "8080" {
		t.Errorf("expected default port 8080, got %s", cfg.Port)
	}
	if cfg.JWTSecret == "" {
		t.Error("expected default JWT secret")
	}
}

func TestLoadFromEnv(t *testing.T) {
	os.Setenv("PORT", "9090")
	os.Setenv("DB_DSN", "test-dsn")
	os.Setenv("JWT_SECRET", "test-secret")
	defer func() {
		os.Unsetenv("PORT")
		os.Unsetenv("DB_DSN")
		os.Unsetenv("JWT_SECRET")
	}()

	cfg := Load()

	if cfg.Port != "9090" {
		t.Errorf("expected port 9090, got %s", cfg.Port)
	}
	if cfg.DSN != "test-dsn" {
		t.Errorf("expected DSN 'test-dsn', got %s", cfg.DSN)
	}
	if cfg.JWTSecret != "test-secret" {
		t.Errorf("expected JWT secret 'test-secret', got %s", cfg.JWTSecret)
	}
}
