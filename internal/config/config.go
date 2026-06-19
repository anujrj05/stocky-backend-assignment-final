package config

import (
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/sirupsen/logrus"
)

type Config struct {
	ServerAddress       string
	DatabaseURL         string
	LogLevel            logrus.Level
	Timezone            string
	PriceFreshness      time.Duration
	PriceStaleTolerance time.Duration
}

func Load() Config {
	return Config{
		ServerAddress:       getEnv("SERVER_ADDRESS", ":8080"),
		DatabaseURL:         getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5433/assignment?sslmode=disable"),
		LogLevel:            parseLogLevel(getEnv("LOG_LEVEL", "info")),
		Timezone:            getEnv("APP_TIMEZONE", "Asia/Kolkata"),
		PriceFreshness:      parseDurationMinutes(getEnv("PRICE_FRESHNESS_MINUTES", "60"), 60),
		PriceStaleTolerance: parseDurationMinutes(getEnv("PRICE_STALE_TOLERANCE_MINUTES", "1440"), 1440),
	}
}

func getEnv(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func parseLogLevel(value string) logrus.Level {
	lvl, err := logrus.ParseLevel(value)
	if err != nil {
		return logrus.InfoLevel
	}
	return lvl
}

func parseDurationMinutes(value string, fallback int) time.Duration {
	minutes, err := strconv.Atoi(value)
	if err != nil || minutes <= 0 {
		minutes = fallback
	}
	return time.Duration(minutes) * time.Minute
}
