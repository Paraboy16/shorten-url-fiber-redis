package config

import (
	"testing"
	"time"
)

func TestLoad(t *testing.T) {
	t.Setenv("APP_PORT", ":8000")
	t.Setenv("BASE_URL", "https://sho.rt/")
	t.Setenv("API_QUOTA", "5")
	t.Setenv("API_QUOTA_WINDOW_MINUTES", "")
	t.Setenv("TRUSTED_PROXIES", "10.0.0.0/8, 127.0.0.1")

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Port != "8000" || cfg.BaseURL != "https://sho.rt" || cfg.Host != "sho.rt" {
		t.Errorf("unexpected address settings: %+v", cfg)
	}
	if cfg.Quota != 5 || cfg.QuotaWindow != 30*time.Minute {
		t.Errorf("unexpected quota settings: %+v", cfg)
	}
	if len(cfg.TrustedProxies) != 2 || cfg.TrustedProxies[1] != "127.0.0.1" {
		t.Errorf("unexpected proxies: %q", cfg.TrustedProxies)
	}
}

func TestLoadRejectsBadValues(t *testing.T) {
	for key, value := range map[string]string{
		"BASE_URL":                 "sho.rt",
		"API_QUOTA":                "lots",
		"API_QUOTA_WINDOW_MINUTES": "0",
	} {
		t.Run(key, func(t *testing.T) {
			t.Setenv(key, value)
			if _, err := Load(); err == nil {
				t.Errorf("%s=%q was accepted", key, value)
			}
		})
	}
}
