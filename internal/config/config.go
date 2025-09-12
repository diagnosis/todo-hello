package config

import (
	"os"
	"time"
)

type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	JWT      JWTConfig
	Refresh  RefreshConfig
}

type ServerConfig struct {
	Port string
	Env  string
}

type DatabaseConfig struct {
	URL string
}

type JWTConfig struct {
	Secret string
	TTL    time.Duration
}

type RefreshConfig struct {
	TTL time.Duration
}

func Load() *Config {
	env := getEnv("ENV", "dev")
	
	var dbURL string
	switch env {
	case "test":
		dbURL = getEnv("DATABASE_URL_TEST", "postgresql://postgres:postgres@localhost:5432/todo_hello_test?sslmode=disable")
	case "prod":
		dbURL = getEnv("DATABASE_URL", "postgresql://postgres:postgres@localhost:5432/todo_hello")
	default:
		dbURL = getEnv("DATABASE_URL_DEV", "postgresql://postgres:postgres@localhost:5432/todo_hello_dev?sslmode=disable")
	}

	return &Config{
		Server: ServerConfig{
			Port: getEnv("PORT", ":8080"),
			Env:  env,
		},
		Database: DatabaseConfig{
			URL: dbURL,
		},
		JWT: JWTConfig{
			Secret: getEnv("JWT_SECRET", "dev-super-secret-change-me"),
			TTL:    15 * time.Minute,
		},
		Refresh: RefreshConfig{
			TTL: 30 * 24 * time.Hour,
		},
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}