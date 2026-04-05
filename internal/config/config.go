package config

import (
	"os"
)

type Config struct {
	Port      string
	DSN       string
	JWTSecret string
}

func Load() *Config {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	dsn := os.Getenv("DB_DSN")
	if dsn == "" {
		dsn = "host=localhost user=postgres password=postgres dbname=booking port=5432 sslmode=disable TimeZone=UTC"
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "super-secret-jwt-key-for-test-task"
	}

	return &Config{
		Port:      port,
		DSN:       dsn,
		JWTSecret: jwtSecret,
	}
}
