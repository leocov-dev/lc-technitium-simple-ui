package config

import (
	"slices"
	"testing"
	"time"
)

func setEnv(t *testing.T, env map[string]string) {
	t.Helper()
	for _, key := range []string{
		"HTTP_LISTEN_ADDR", "TECHNITIUM_TIMEOUT_SECONDS", "MIN_DISABLE_MINUTES",
		"MAX_DISABLE_MINUTES", "DISABLE_PRESETS_MINUTES", "LOG_LEVEL",
	} {
		t.Setenv(key, "")
	}
	t.Setenv("TECHNITIUM_BASE_URL", "http://dns.example/")
	t.Setenv("TECHNITIUM_TOKEN", "token")
	for k, v := range env {
		t.Setenv(k, v)
	}
}

func TestLoadDefaults(t *testing.T) {
	setEnv(t, nil)
	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ListenAddr != ":8080" || cfg.TechnitiumBaseURL != "http://dns.example" ||
		cfg.TechnitiumTimeout != 5*time.Second || cfg.MinDisableMinutes != 1 ||
		cfg.MaxDisableMinutes != 1440 || cfg.LogLevel != "info" ||
		!slices.Equal(cfg.DisablePresets, []int{1, 5, 10, 60}) {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
}

func TestLoadPresets(t *testing.T) {
	tests := map[string]struct {
		env  map[string]string
		want []int
	}{
		"explicit":                    {map[string]string{"DISABLE_PRESETS_MINUTES": "2, 15,"}, []int{2, 15}},
		"defaults filtered to bounds": {map[string]string{"MAX_DISABLE_MINUTES": "30"}, []int{1, 5, 10}},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			setEnv(t, tt.env)
			cfg, err := Load()
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(cfg.DisablePresets, tt.want) {
				t.Fatalf("got %v, want %v", cfg.DisablePresets, tt.want)
			}
		})
	}
}

func TestLoadRejectsInvalid(t *testing.T) {
	tests := map[string]map[string]string{
		"missing url":          {"TECHNITIUM_BASE_URL": ""},
		"missing token":        {"TECHNITIUM_TOKEN": ""},
		"timeout with unit":    {"TECHNITIUM_TIMEOUT_SECONDS": "5s"},
		"zero timeout":         {"TECHNITIUM_TIMEOUT_SECONDS": "0"},
		"zero min":             {"MIN_DISABLE_MINUTES": "0"},
		"non-numeric max":      {"MAX_DISABLE_MINUTES": "lots"},
		"max below min":        {"MIN_DISABLE_MINUTES": "10", "MAX_DISABLE_MINUTES": "5"},
		"preset not a number":  {"DISABLE_PRESETS_MINUTES": "5,x"},
		"preset out of bounds": {"DISABLE_PRESETS_MINUTES": "5,2000"},
	}
	for name, env := range tests {
		t.Run(name, func(t *testing.T) {
			setEnv(t, env)
			if _, err := Load(); err == nil {
				t.Fatal("expected an error")
			}
		})
	}
}
