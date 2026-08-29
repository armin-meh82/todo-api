package config

import (
	"errors"
	"os"
)

type Config struct {
	DatabaseHost     string
	DatabasePort     string
	DatabaseUser     string
	DatabasePassword string
	DatabaseName     string

	JWTSecret string

	ServerPort string
}

func Load() (Config, error) {
	cfg := Config{
		DatabaseHost:     os.Getenv("DATABASE_HOST"),
		DatabasePort:     os.Getenv("DATABASE_PORT"),
		DatabaseUser:     os.Getenv("DATABASE_USER"),
		DatabasePassword: os.Getenv("DATABASE_PASSWORD"),
		DatabaseName:     os.Getenv("DATABASE_NAME"),

		JWTSecret: os.Getenv("JWT_SECRET"),

		ServerPort: os.Getenv("SERVER_PORT"),
	}

	if cfg.DatabaseHost == "" {
		return Config{}, errors.New("DATABASE_HOST is required")
	}

	if cfg.DatabasePort == "" {
		return Config{}, errors.New("DATABASE_PORT is required")
	}

	if cfg.DatabaseUser == "" {
		return Config{}, errors.New("DATABASE_USER is required")
	}

	if cfg.DatabaseName == "" {
		return Config{}, errors.New("DATABASE_NAME is required")
	}

	if cfg.JWTSecret == "" {
		return Config{}, errors.New("JWT_SECRET is required")
	}

	if cfg.ServerPort == "" {
		cfg.ServerPort = "8080"
	}

	return cfg, nil
}
