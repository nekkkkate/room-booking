package config

import (
	"os"
	"strconv"
)

type Config struct {
	ServerPort         string
	DBDSN              string
	JWTSecret          string
	SlotGenerationDays int
}

func Load() *Config {
	days, err := strconv.Atoi(getEnv("SLOT_GENERATION_DAYS", "90"))
	if err != nil {
		days = 90
	}
	return &Config{
		ServerPort:         getEnv("SERVER_PORT", "8080"),
		DBDSN:              getEnv("DB_DSN", "postgres://postgres:postgres@localhost:5432/room_booking?sslmode=disable"),
		JWTSecret:          getEnv("JWT_SECRET", "katushamakingdefaultsecretword32"),
		SlotGenerationDays: days,
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
