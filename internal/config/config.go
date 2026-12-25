package config

import (
	"fmt"
	"os"
	"strings"
)

// Config holds process configuration loaded from the environment.
type Config struct {
	Port               string
	DBPath             string
	SessionSecret      string
	SeedFamilyUsername string
	SeedFamilyPassword string
	SeedAdminUsername  string
	SeedAdminPassword  string
}

func Load() (Config, error) {
	cfg := Config{
		Port:               getenv("PORT", "8080"),
		DBPath:             getenv("DB_PATH", "blog.db"),
		SessionSecret:      os.Getenv("SESSION_SECRET"),
		SeedFamilyUsername: os.Getenv("SEED_FAMILY_USERNAME"),
		SeedFamilyPassword: os.Getenv("SEED_FAMILY_PASSWORD"),
		SeedAdminUsername:  os.Getenv("SEED_ADMIN_USERNAME"),
		SeedAdminPassword:  os.Getenv("SEED_ADMIN_PASSWORD"),
	}
	if strings.TrimSpace(cfg.SessionSecret) == "" {
		return Config{}, fmt.Errorf("SESSION_SECRET is required")
	}
	return cfg, nil
}

func getenv(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}
