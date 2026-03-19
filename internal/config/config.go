package config

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/viper"
)

type Config struct {
	ListenAddr        string
	TechnitiumBaseURL string
	TechnitiumToken   string
	TechnitiumTimeout time.Duration
	MinDisableMinutes int
	MaxDisableMinutes int
	DisablePresets    []int
	LogLevel          string
}

func Load() (Config, error) {
	v := viper.New()
	v.AutomaticEnv()
	v.SetDefault("HTTP_LISTEN_ADDR", ":8080")
	v.SetDefault("TECHNITIUM_TIMEOUT_SECONDS", 5)
	v.SetDefault("MIN_DISABLE_MINUTES", 1)
	v.SetDefault("MAX_DISABLE_MINUTES", 1440)
	v.SetDefault("LOG_LEVEL", "info")

	cfg := Config{
		ListenAddr:        strings.TrimSpace(v.GetString("HTTP_LISTEN_ADDR")),
		TechnitiumBaseURL: strings.TrimRight(strings.TrimSpace(v.GetString("TECHNITIUM_BASE_URL")), "/"),
		TechnitiumToken:   strings.TrimSpace(v.GetString("TECHNITIUM_TOKEN")),
		TechnitiumTimeout: time.Duration(v.GetInt("TECHNITIUM_TIMEOUT_SECONDS")) * time.Second,
		MinDisableMinutes: v.GetInt("MIN_DISABLE_MINUTES"),
		MaxDisableMinutes: v.GetInt("MAX_DISABLE_MINUTES"),
		DisablePresets:    []int{1, 5, 10, 60},
		LogLevel:          strings.TrimSpace(v.GetString("LOG_LEVEL")),
	}

	if presets := strings.TrimSpace(v.GetString("DISABLE_PRESETS_MINUTES")); presets != "" {
		parsed, err := parseIntList(presets)
		if err != nil {
			return Config{}, fmt.Errorf("parse DISABLE_PRESETS_MINUTES: %w", err)
		}
		if len(parsed) > 0 {
			cfg.DisablePresets = parsed
		}
	}

	if cfg.TechnitiumBaseURL == "" {
		return Config{}, fmt.Errorf("TECHNITIUM_BASE_URL is required")
	}
	if cfg.TechnitiumToken == "" {
		return Config{}, fmt.Errorf("TECHNITIUM_TOKEN is required")
	}
	if cfg.MinDisableMinutes < 0 || cfg.MaxDisableMinutes < cfg.MinDisableMinutes {
		return Config{}, fmt.Errorf("invalid min/max disable minute bounds")
	}
	if cfg.LogLevel == "" {
		cfg.LogLevel = "info"
	}

	return cfg, nil
}

func parseIntList(raw string) ([]int, error) {
	parts := strings.Split(raw, ",")
	vals := make([]int, 0, len(parts))
	for _, p := range parts {
		trimmed := strings.TrimSpace(p)
		if trimmed == "" {
			continue
		}
		n, err := strconv.Atoi(trimmed)
		if err != nil {
			return nil, fmt.Errorf("invalid int %q", trimmed)
		}
		vals = append(vals, n)
	}
	return vals, nil
}
