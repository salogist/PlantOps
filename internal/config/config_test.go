package config

import (
	"os"
	"testing"
	"time"
)

func TestConfigLoadDefaults(t *testing.T) {
	cfg, err := Load()
	if err != nil {
		t.Fatalf("expected valid default config, got err: %v", err)
	}

	if cfg.Port != 8080 {
		t.Errorf("expected port 8080, got %d", cfg.Port)
	}
	if cfg.Environment != "development" {
		t.Errorf("expected env development, got %s", cfg.Environment)
	}
	if cfg.MaxRequestBodyBytes != 1048576 {
		t.Errorf("expected max body 1MB, got %d", cfg.MaxRequestBodyBytes)
	}
	if cfg.SessionTTL != 7*24*time.Hour {
		t.Errorf("expected session ttl 7 days, got %v", cfg.SessionTTL)
	}
}

func TestConfigValidationErrors(t *testing.T) {
	tests := []struct {
		name    string
		mutate  func(*Config)
		wantErr bool
	}{
		{
			name: "invalid port 0",
			mutate: func(c *Config) {
				c.Port = 0
			},
			wantErr: true,
		},
		{
			name: "invalid port 70000",
			mutate: func(c *Config) {
				c.Port = 70000
			},
			wantErr: true,
		},
		{
			name: "empty db URL",
			mutate: func(c *Config) {
				c.DatabaseURL = ""
			},
			wantErr: true,
		},
		{
			name: "negative max conns",
			mutate: func(c *Config) {
				c.DatabaseMaxConns = 0
			},
			wantErr: true,
		},
		{
			name: "min conns greater than max conns",
			mutate: func(c *Config) {
				c.DatabaseMinConns = 50
				c.DatabaseMaxConns = 10
			},
			wantErr: true,
		},
		{
			name: "empty cookie name",
			mutate: func(c *Config) {
				c.SessionCookieName = "   "
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := Load()
			if err != nil {
				t.Fatalf("failed to load base config: %v", err)
			}
			tt.mutate(cfg)
			err = cfg.Validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestConfigEnvOverrides(t *testing.T) {
	os.Setenv("PORT", "9090")
	os.Setenv("ENV", "production")
	os.Setenv("SESSION_COOKIE_SECURE", "true")
	defer func() {
		os.Unsetenv("PORT")
		os.Unsetenv("ENV")
		os.Unsetenv("SESSION_COOKIE_SECURE")
	}()

	cfg, err := Load()
	if err != nil {
		t.Fatalf("failed to load overridden config: %v", err)
	}

	if cfg.Port != 9090 {
		t.Errorf("expected port 9090, got %d", cfg.Port)
	}
	if cfg.Environment != "production" {
		t.Errorf("expected env production, got %s", cfg.Environment)
	}
	if !cfg.SessionCookieSecure {
		t.Errorf("expected secure cookie true")
	}
}
