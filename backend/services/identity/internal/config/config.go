package config

import (
	"log"
	"time"

	"github.com/mikail-tommard/team-manager/libs/config"
)

type Config struct {
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string

	JWTSecret     string
	JWTIssuer     string
	JWTAccessTTL  time.Duration
	JWTRefreshTTL time.Duration

	HttpPort string
}

func NewConfig() *Config {
	jwtAccessTTL, err := time.ParseDuration(config.GetEnv("JWT_ACCESS_TTL", "15m"))
	if err != nil {
		log.Fatalf("invalid JWT_ACCESS_TTL: %v", err)
	}
	jwtRefreshTTL, err := time.ParseDuration(config.GetEnv("JWT_REFRESH_TTL", "168h"))
	if err != nil {
		log.Fatalf("invalid JWT_REFRESH_TTL: %v", err)
	}

	return &Config{
		DBHost:        config.MustGetEnv("DB_HOST"),
		DBPort:        config.MustGetEnv("DB_PORT"),
		DBUser:        config.MustGetEnv("DB_USER"),
		DBPassword:    config.MustGetEnv("DB_PASSWORD"),
		DBName:        config.MustGetEnv("DB_NAME"),
		JWTSecret:     config.MustGetEnv("JWT_SECRET"),
		JWTIssuer:     config.MustGetEnv("JWT_ISSUER"),
		JWTAccessTTL:  jwtAccessTTL,
		JWTRefreshTTL: jwtRefreshTTL,
		HttpPort:      config.GetEnv("HTTP_PORT", "8081"),
	}
}
