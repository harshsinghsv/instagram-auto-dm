package config

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds all runtime settings loaded from environment variables.
type Config struct {
	Port            string
	DatabaseURL     string
	BaseURL         string
	FrontendURL     string
	CORSOrigins     []string
	JWTSecret       []byte
	TokenEncKeyHex  string
	MetaAppID       string
	MetaAppSecret   string
	MetaRedirectURI string
	VerifyToken     string
	GraphAPIVersion string

	// Optional single-account fallback for simple self-hosted deployments
	DefaultAccessToken  string
	DefaultIGBusinessID string
	DefaultKeywords     []string
	DefaultDMMessage    string

	// Queue & worker settings
	WorkerCount      int
	DMDelay          time.Duration
	MaxRetries       int
	RetryBackoffBase time.Duration
	PollInterval     time.Duration
	RateLimitPerMin  int
	AllowUnsignedDev bool
}

// Load reads environment variables into a validated Config.
func Load() (Config, error) {
	jwtSecret := os.Getenv("JWT_SECRET")
	if len(jwtSecret) < 16 {
		if isProduction() {
			return Config{}, fmt.Errorf("JWT_SECRET must be set and at least 16 characters in production")
		}
		buf := make([]byte, 32)
		if _, err := rand.Read(buf); err != nil {
			return Config{}, fmt.Errorf("failed to generate dev JWT secret: %w", err)
		}
		jwtSecret = hex.EncodeToString(buf)
		log.Println("WARN: JWT_SECRET not set; generated ephemeral dev secret (set JWT_SECRET for persistent sessions)")
	}

	encKey := os.Getenv("TOKEN_ENC_KEY")
	if encKey != "" && len(encKey) != 64 {
		return Config{}, fmt.Errorf("TOKEN_ENC_KEY must be a 64-character hex string (32 bytes for AES-256-GCM)")
	}
	if encKey == "" && isProduction() {
		return Config{}, fmt.Errorf("TOKEN_ENC_KEY must be set in production to encrypt IG access tokens")
	}

	delay := parseDuration("DM_DELAY", 5*time.Second)
	pollInterval := parseDuration("QUEUE_POLL_INTERVAL", 1*time.Second)

	keywords := parseList(os.Getenv("KEYWORDS"))
	corsOrigins := parseList(os.Getenv("CORS_ORIGINS"))
	if len(corsOrigins) == 0 {
		corsOrigins = []string{"http://localhost:5173", "http://localhost:3000"}
	}

	baseURL := strings.TrimRight(getEnv("BASE_URL", "http://localhost:8080"), "/")
	frontendFallback := "http://localhost:5173"
	if isProduction() {
		frontendFallback = baseURL
	}
	redirectURI := getEnv("META_REDIRECT_URI", baseURL+"/api/oauth/meta/callback")

	return Config{
		Port:                getEnv("PORT", "8080"),
		DatabaseURL:         getEnv("DATABASE_URL", ""),
		BaseURL:             baseURL,
		FrontendURL:         strings.TrimRight(getEnv("FRONTEND_URL", frontendFallback), "/"),
		CORSOrigins:         corsOrigins,
		JWTSecret:           []byte(jwtSecret),
		TokenEncKeyHex:      encKey,
		MetaAppID:           os.Getenv("META_APP_ID"),
		MetaAppSecret:       os.Getenv("META_APP_SECRET"),
		MetaRedirectURI:     redirectURI,
		VerifyToken:         os.Getenv("VERIFY_TOKEN"),
		GraphAPIVersion:     getEnv("GRAPH_API_VERSION", "v22.0"),
		DefaultAccessToken:  os.Getenv("ACCESS_TOKEN"),
		DefaultIGBusinessID: os.Getenv("IG_BUSINESS_ID"),
		DefaultKeywords:     keywords,
		DefaultDMMessage:    getEnv("DM_MESSAGE", "Hey @{{username}}! Thanks for commenting — here is what you asked for."),
		WorkerCount:         parseInt("WORKER_COUNT", 4, 1, 64),
		DMDelay:             delay,
		MaxRetries:          parseInt("MAX_RETRIES", 4, 0, 10),
		RetryBackoffBase:    parseDuration("RETRY_BACKOFF_BASE", 5*time.Second),
		PollInterval:        pollInterval,
		RateLimitPerMin:     parseInt("RATE_LIMIT_PER_MIN", 30, 1, 500),
		AllowUnsignedDev:    strings.EqualFold(os.Getenv("ALLOW_UNSIGNED_WEBHOOKS"), "true") && !isProduction(),
	}, nil
}

func isProduction() bool {
	env := strings.ToLower(os.Getenv("APP_ENV"))
	return env == "production" || env == "prod"
}

func getEnv(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func parseList(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.TrimSpace(strings.ToLower(p)); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func parseInt(key string, fallback, minVal, maxVal int) int {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	if v < minVal {
		return minVal
	}
	if v > maxVal {
		return maxVal
	}
	return v
}

func parseDuration(key string, fallback time.Duration) time.Duration {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback
	}
	d, err := time.ParseDuration(raw)
	if err != nil || d < 0 {
		return fallback
	}
	return d
}
