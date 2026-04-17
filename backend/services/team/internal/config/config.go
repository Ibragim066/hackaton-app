package config

import "github.com/mikail-tommard/team-manager/libs/config"

type Config struct {
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	JWTSecret  string
	HTTPPort   string
}

func New() *Config {
	return &Config{
		DBHost:     config.MustGetEnv("DB_HOST"),
		DBPort:     config.MustGetEnv("DB_PORT"),
		DBUser:     config.MustGetEnv("DB_USER"),
		DBPassword: config.MustGetEnv("DB_PASSWORD"),
		DBName:     config.MustGetEnv("DB_NAME"),
		JWTSecret:  config.MustGetEnv("JWT_SECRET"),
		HTTPPort:   config.GetEnv("HTTP_PORT", "8082"),
	}
}
