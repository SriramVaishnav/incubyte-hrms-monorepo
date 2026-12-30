package config

import (
	"errors"
	"os"

	"github.com/joho/godotenv"
)

const defaultPort = "8080"

const minSecretLength = 32

var (
	ErrMissingDatabaseURL = errors.New("DATABASE_URL is required")
	ErrWeakAuthSecret     = errors.New("AUTH_SECRET must be at least 32 characters")
	ErrMissingEmailFrom   = errors.New("EMAIL_FROM is required with RESEND_API_KEY")
)

type Config struct {
	Port         string
	DatabaseURL  string
	AuthSecret   string
	ResendAPIKey string
	EmailFrom    string
}

func Load() (Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return Config{}, err
	}
	return fromEnv(os.Getenv)
}

func fromEnv(getenv func(string) string) (Config, error) {
	cfg := Config{
		Port:         getenv("PORT"),
		DatabaseURL:  getenv("DATABASE_URL"),
		AuthSecret:   getenv("AUTH_SECRET"),
		ResendAPIKey: getenv("RESEND_API_KEY"),
		EmailFrom:    getenv("EMAIL_FROM"),
	}
	if cfg.Port == "" {
		cfg.Port = defaultPort
	}
	if cfg.DatabaseURL == "" {
		return Config{}, ErrMissingDatabaseURL
	}
	return cfg, nil
}

func (c Config) ValidateServer() error {
	if len(c.AuthSecret) < minSecretLength {
		return ErrWeakAuthSecret
	}
	if c.ResendAPIKey != "" && c.EmailFrom == "" {
		return ErrMissingEmailFrom
	}
	return nil
}
