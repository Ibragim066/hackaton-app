package config

import (
	"os"
)

type Config struct {
	HTTPPort    string
	PostgresDSN string
}

func Load() Config {
	port := os.Getenv("IDEA_HTTP_PORT")
	if port == "" {
		port = "8083"
	}

	dsn := os.Getenv("IDEA_POSTGRES_DSN")
	if dsn == "" {
		dsn = "postgres://postgres:postgres@localhost:5432/team_manager?sslmode=disable"
	}

	return Config{
		HTTPPort:    port,
		PostgresDSN: dsn,
	}
}
