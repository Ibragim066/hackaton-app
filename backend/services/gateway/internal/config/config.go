package config

import "github.com/mikail-tommard/team-manager/libs/config"

type Config struct {
	HTTPPort    string
	IdentityURL string
	TeamURL     string
	IdeaURL     string
}

func New() *Config {
	return &Config{
		HTTPPort:    config.GetEnv("HTTP_PORT", "8080"),
		IdentityURL: config.GetEnv("IDENTITY_URL", "http://identity:8081"),
		TeamURL:     config.GetEnv("TEAM_URL", "http://team:8082"),
		IdeaURL:     config.GetEnv("IDEA_URL", "http://idea:8083"),
	}
}
