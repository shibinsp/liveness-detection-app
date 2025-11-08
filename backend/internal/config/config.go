package config

import (
	"os"
)

type Config struct {
	Port          string
	JWTSecret     string
	DatabasePath  string
	Environment   string
	CORSOrigin    string
	MaxFrameSize  int64
	SessionTimeout int
}

func Load() *Config {
	return &Config{
		Port:           getEnv("PORT", "8080"),
		JWTSecret:      getEnv("JWT_SECRET", "default-secret-key-change-in-production-minimum-256-bits"),
		DatabasePath:   getEnv("DATABASE_PATH", "./data/liveness.db"),
		Environment:    getEnv("ENVIRONMENT", "development"),
		CORSOrigin:     getEnv("CORS_ORIGIN", "http://localhost:5173"),
		MaxFrameSize:   parseInt64(getEnv("MAX_FRAME_SIZE", "1048576")), // 1MB default
		SessionTimeout: parseInt(getEnv("SESSION_TIMEOUT", "300")),        // 5 minutes default
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func parseInt(s string) int {
	var result int
	for _, char := range s {
		if char >= '0' && char <= '9' {
			result = result*10 + int(char-'0')
		} else {
			return 0
		}
	}
	return result
}

func parseInt64(s string) int64 {
	var result int64
	for _, char := range s {
		if char >= '0' && char <= '9' {
			result = result*10 + int64(char-'0')
		} else {
			return 0
		}
	}
	return result
}

