package config

import (
	"log/slog"
	"os"
	"strings"
	"time"
)

type Config struct {
	HttpAddress         string        `json:"http_address"`
	LogLevel            slog.Level    `json:"log_level"`
	LLMGenerateInterval time.Duration `json:"llm_generate_intervals"`
}

func Load() Config {
	return Config{
		HttpAddress:         getEnv("HTTP_ADDRESS", "localhost:8080"),
		LogLevel:            getEnvLogLevel("LOG_LEVEL", slog.LevelInfo),
		LLMGenerateInterval: getEnvDuration("LLM_GENERATE_INTERVAL", 300*time.Millisecond),
	}
}

func getEnv(key string, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

func getEnvLogLevel(key string, fallback slog.Level) slog.Level {
	switch strings.ToLower(getEnv(key, "")) {
	case "debug":
		return slog.LevelDebug
	case "info":
		return slog.LevelInfo
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return fallback
	}
}

func getEnvDuration(key string, fallback time.Duration) time.Duration {
	raw, ok := os.LookupEnv(key)
	if !ok {
		return fallback
	}

	value, err := time.ParseDuration(raw)
	if err != nil {
		return fallback
	}
	return value
}
