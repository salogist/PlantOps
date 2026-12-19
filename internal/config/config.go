package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Environment             string        `json:"environment"`
	Port                    int           `json:"port"`
	DatabaseURL             string        `json:"-"`
	DatabaseReadURL         string        `json:"-"`
	RedisURL                string        `json:"-"`
	DatabaseMaxConns        int32         `json:"database_max_conns"`
	DatabaseMinConns        int32         `json:"database_min_conns"`
	DatabaseMaxIdleTime     time.Duration `json:"database_max_idle_time"`
	DatabaseMaxLifetime     time.Duration `json:"database_max_lifetime"`
	RequestTimeout          time.Duration `json:"request_timeout"`
	ServerReadTimeout       time.Duration `json:"server_read_timeout"`
	ServerWriteTimeout      time.Duration `json:"server_write_timeout"`
	ServerIdleTimeout       time.Duration `json:"server_idle_timeout"`
	ShutdownTimeout         time.Duration `json:"shutdown_timeout"`
	MaxRequestBodyBytes     int64         `json:"max_request_body_bytes"`
	SessionCookieName       string        `json:"session_cookie_name"`
	SessionTTL              time.Duration `json:"session_ttl"`
	SessionCookieSecure     bool          `json:"session_cookie_secure"`
	AllowedOrigins          []string      `json:"allowed_origins"`
	TrustProxy              bool          `json:"trust_proxy"`
	RateLimitRequestsPerMin int           `json:"rate_limit_requests_per_min"`
	RateLimitLoginAttempts  int           `json:"rate_limit_login_attempts"`
	RateLimitLoginWindow    time.Duration `json:"rate_limit_login_window"`
	LogLevel                string        `json:"log_level"`
}

func Load() (*Config, error) {
	cfg := &Config{
		Environment:             getEnv("ENV", "development"),
		Port:                    getEnvInt("PORT", 8080),
		DatabaseURL:             getEnv("DATABASE_URL", "postgres://plantops:plantops_secret_password@localhost:5432/plantops_dev?sslmode=disable"),
		DatabaseReadURL:         getEnv("DATABASE_READ_URL", ""),
		RedisURL:                getEnv("REDIS_URL", ""),
		DatabaseMaxConns:        int32(getEnvInt("DATABASE_MAX_CONNS", 25)),
		DatabaseMinConns:        int32(getEnvInt("DATABASE_MIN_CONNS", 5)),
		DatabaseMaxIdleTime:     getEnvDuration("DATABASE_MAX_IDLE_TIME", 15*time.Minute),
		DatabaseMaxLifetime:     getEnvDuration("DATABASE_MAX_LIFETIME", 1*time.Hour),
		RequestTimeout:          getEnvDuration("REQUEST_TIMEOUT", 15*time.Second),
		ServerReadTimeout:       getEnvDuration("SERVER_READ_TIMEOUT", 10*time.Second),
		ServerWriteTimeout:      getEnvDuration("SERVER_WRITE_TIMEOUT", 30*time.Second),
		ServerIdleTimeout:       getEnvDuration("SERVER_IDLE_TIMEOUT", 60*time.Second),
		ShutdownTimeout:         getEnvDuration("SHUTDOWN_TIMEOUT", 10*time.Second),
		MaxRequestBodyBytes:     int64(getEnvInt("MAX_REQUEST_BODY_BYTES", 1048576)), // 1 MB
		SessionCookieName:       getEnv("SESSION_COOKIE_NAME", "plantops_session"),
		SessionTTL:              getEnvDuration("SESSION_TTL", 7*24*time.Hour), // 7 days
		SessionCookieSecure:     getEnvBool("SESSION_COOKIE_SECURE", false),
		AllowedOrigins:          getEnvSlice("ALLOWED_ORIGINS", []string{"http://localhost:3000", "http://localhost:8080", "http://localhost:5173"}),
		TrustProxy:              getEnvBool("TRUST_PROXY", false),
		RateLimitRequestsPerMin: getEnvInt("RATE_LIMIT_REQUESTS_PER_MIN", 120),
		RateLimitLoginAttempts:  getEnvInt("RATE_LIMIT_LOGIN_ATTEMPTS", 10),
		RateLimitLoginWindow:    getEnvDuration("RATE_LIMIT_LOGIN_WINDOW", 15*time.Minute),
		LogLevel:                getEnv("LOG_LEVEL", "info"),
	}

	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("configuration validation failed: %w", err)
	}

	return cfg, nil
}

func (c *Config) Validate() error {
	if c.Port <= 0 || c.Port > 65535 {
		return fmt.Errorf("invalid port: %d (must be between 1 and 65535)", c.Port)
	}
	if strings.TrimSpace(c.DatabaseURL) == "" {
		return fmt.Errorf("database URL cannot be empty")
	}
	if _, err := url.Parse(c.DatabaseURL); err != nil {
		return fmt.Errorf("invalid database URL: %w", err)
	}
	if c.DatabaseMaxConns <= 0 {
		return fmt.Errorf("database max conns must be positive")
	}
	if c.DatabaseMinConns < 0 || c.DatabaseMinConns > c.DatabaseMaxConns {
		return fmt.Errorf("database min conns must be between 0 and max conns")
	}
	if c.MaxRequestBodyBytes <= 0 {
		return fmt.Errorf("max request body bytes must be positive")
	}
	if c.SessionTTL <= 0 {
		return fmt.Errorf("session TTL must be positive")
	}
	if strings.TrimSpace(c.SessionCookieName) == "" {
		return fmt.Errorf("session cookie name cannot be empty")
	}
	return nil
}

func getEnv(key, defaultVal string) string {
	if val, ok := os.LookupEnv(key); ok && strings.TrimSpace(val) != "" {
		return strings.TrimSpace(val)
	}
	return defaultVal
}

func getEnvInt(key string, defaultVal int) int {
	if val, ok := os.LookupEnv(key); ok {
		if intVal, err := strconv.Atoi(strings.TrimSpace(val)); err == nil {
			return intVal
		}
	}
	return defaultVal
}

func getEnvBool(key string, defaultVal bool) bool {
	if val, ok := os.LookupEnv(key); ok {
		if boolVal, err := strconv.ParseBool(strings.TrimSpace(val)); err == nil {
			return boolVal
		}
	}
	return defaultVal
}

func getEnvDuration(key string, defaultVal time.Duration) time.Duration {
	if val, ok := os.LookupEnv(key); ok {
		if d, err := time.ParseDuration(strings.TrimSpace(val)); err == nil {
			return d
		}
	}
	return defaultVal
}

func getEnvSlice(key string, defaultVal []string) []string {
	if val, ok := os.LookupEnv(key); ok && strings.TrimSpace(val) != "" {
		parts := strings.Split(val, ",")
		var res []string
		for _, p := range parts {
			if trimmed := strings.TrimSpace(p); trimmed != "" {
				res = append(res, trimmed)
			}
		}
		return res
	}
	return defaultVal
}
