package config

import (
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Host     string
	Port     string
	PublicURL string
	Env      string

	JWTSecret  string
	JWTExpiry  time.Duration

	DBPath string

	UploadDir          string
	MaxUploadMB        int64
	UploadRetentionDays int

	STUNURLs      []string
	TURNURL       string
	TURNUsername  string
	TURNPassword  string

	MaxRoomParticipants int
	RateLimitRPM        int
}

func Load() *Config {
	return &Config{
		Host:      getEnv("CALLERZ_HOST", "0.0.0.0"),
		Port:      getEnv("CALLERZ_PORT", "8080"),
		PublicURL: getEnv("CALLERZ_PUBLIC_URL", "http://localhost:8080"),
		Env:       getEnv("CALLERZ_ENV", "development"),

		JWTSecret: getEnv("CALLERZ_JWT_SECRET", "dev-secret-change-in-production-min-32-chars"),
		JWTExpiry: parseDuration(getEnv("CALLERZ_JWT_EXPIRY", "168h")),

		DBPath: getEnv("CALLERZ_DB_PATH", "./data/callerz.db"),

		UploadDir:           getEnv("CALLERZ_UPLOAD_DIR", "./data/uploads"),
		MaxUploadMB:         int64(getEnvInt("CALLERZ_MAX_UPLOAD_MB", 25)),
		UploadRetentionDays: getEnvInt("CALLERZ_UPLOAD_RETENTION_DAYS", 30),

		STUNURLs:     parseList(getEnv("CALLERZ_STUN_URLS", "stun:stun.l.google.com:19302")),
		TURNURL:      getEnv("CALLERZ_TURN_URL", ""),
		TURNUsername: getEnv("CALLERZ_TURN_USERNAME", ""),
		TURNPassword: getEnv("CALLERZ_TURN_PASSWORD", ""),

		MaxRoomParticipants: getEnvInt("CALLERZ_MAX_ROOM_PARTICIPANTS", 50),
		RateLimitRPM:        getEnvInt("CALLERZ_RATE_LIMIT_RPM", 120),
	}
}

func (c *Config) Addr() string {
	return c.Host + ":" + c.Port
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}

func parseDuration(s string) time.Duration {
	d, err := time.ParseDuration(s)
	if err != nil {
		return 168 * time.Hour
	}
	return d
}

func parseList(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
