// Package config reads the service settings from environment variables.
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
	Port           string
	BaseURL        string // public address that short links are built from, no trailing slash
	Host           string // hostname part of BaseURL
	RedisAddr      string
	RedisPassword  string
	Quota          int           // links one IP may create per QuotaWindow
	QuotaWindow    time.Duration // length of the rate limit window
	TrustedProxies []string      // proxies whose X-Real-IP header is believed
}

func Load() (Config, error) {
	cfg := Config{
		Port:          strings.TrimPrefix(getEnv("APP_PORT", "3000"), ":"),
		BaseURL:       strings.TrimRight(getEnv("BASE_URL", "http://localhost:3000"), "/"),
		RedisAddr:     getEnv("DB_ADDR", "localhost:6379"),
		RedisPassword: os.Getenv("DB_PASS"),
	}

	base, err := url.Parse(cfg.BaseURL)
	if err != nil || base.Hostname() == "" || (base.Scheme != "http" && base.Scheme != "https") {
		return Config{}, fmt.Errorf("BASE_URL must look like https://example.com, got %q", cfg.BaseURL)
	}
	cfg.Host = base.Hostname()

	if cfg.Quota, err = positiveInt("API_QUOTA", 10); err != nil {
		return Config{}, err
	}
	minutes, err := positiveInt("API_QUOTA_WINDOW_MINUTES", 30)
	if err != nil {
		return Config{}, err
	}
	cfg.QuotaWindow = time.Duration(minutes) * time.Minute

	for _, proxy := range strings.Split(os.Getenv("TRUSTED_PROXIES"), ",") {
		if proxy = strings.TrimSpace(proxy); proxy != "" {
			cfg.TrustedProxies = append(cfg.TrustedProxies, proxy)
		}
	}
	return cfg, nil
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func positiveInt(key string, fallback int) (int, error) {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n <= 0 {
		return 0, fmt.Errorf("%s must be a positive number, got %q", key, raw)
	}
	return n, nil
}
