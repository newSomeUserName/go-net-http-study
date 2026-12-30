package main

import (
	"errors"
	"os"
	"strings"
)

type Config struct {
	DatabaseURL string
	Port        string
}

func loadConfig() (Config, error) {
	dbURL := os.Getenv("DATABASE_URL")
	if strings.TrimSpace(dbURL) == "" {
		return Config{}, errors.New("database connection string is not provided")
	}
	port := strings.TrimSpace(os.Getenv("PORT"))
	if port == "" {
		port = "8080"
	}
	return Config{DatabaseURL: dbURL, Port: port}, nil
}
