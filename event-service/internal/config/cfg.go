package config

import (
	"errors"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL string
	Port        string
}

func Load() (*Config, error) {
	_ = godotenv.Load(".env")

	db := os.Getenv("DATABASE_URL")
	if db == "" {
		return nil, errors.New("DATABASE_URL не поставлен")

	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	return &Config{db, port}, nil
}
