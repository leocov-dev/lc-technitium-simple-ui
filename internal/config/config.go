package config

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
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

var defaultPresets = []int{1, 5, 10, 60}

func Load() (Config, error) {
	cfg := Config{
		ListenAddr:        envString("HTTP_LISTEN_ADDR", ":8080"),
		TechnitiumBaseURL: strings.TrimRight(envString("TECHNITIUM_BASE_URL", ""), "/"),
		TechnitiumToken:   envString("TECHNITIUM_TOKEN", ""),
		LogLevel:          envString("LOG_LEVEL", "info"),
	}

	if cfg.TechnitiumBaseURL == "" {
		return Config{}, fmt.Errorf("TECHNITIUM_BASE_URL is required")
	}
	if cfg.TechnitiumToken == "" {
		return Config{}, fmt.Errorf("TECHNITIUM_TOKEN is required")
	}

	timeoutSeconds, err := envPositiveInt("TECHNITIUM_TIMEOUT_SECONDS", 5)
	if err != nil {
		return Config{}, err
	}
	cfg.TechnitiumTimeout = time.Duration(timeoutSeconds) * time.Second

	if cfg.MinDisableMinutes, err = envPositiveInt("MIN_DISABLE_MINUTES", 1); err != nil {
		return Config{}, err
	}
	if cfg.MaxDisableMinutes, err = envPositiveInt("MAX_DISABLE_MINUTES", 1440); err != nil {
		return Config{}, err
	}
	if cfg.MaxDisableMinutes < cfg.MinDisableMinutes {
		return Config{}, fmt.Errorf("MAX_DISABLE_MINUTES (%d) must not be less than MIN_DISABLE_MINUTES (%d)",
			cfg.MaxDisableMinutes, cfg.MinDisableMinutes)
	}

	if cfg.DisablePresets, err = loadPresets(cfg.MinDisableMinutes, cfg.MaxDisableMinutes); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

// loadPresets rejects explicitly configured presets that are out of bounds, but
// only filters the defaults so that narrowing the bounds alone stays valid.
func loadPresets(minMinutes, maxMinutes int) ([]int, error) {
	outOfBounds := func(n int) bool { return n < minMinutes || n > maxMinutes }

	presets, err := parseIntList(envString("DISABLE_PRESETS_MINUTES", ""))
	if err != nil {
		return nil, fmt.Errorf("parse DISABLE_PRESETS_MINUTES: %w", err)
	}
	if len(presets) == 0 {
		return slices.DeleteFunc(slices.Clone(defaultPresets), outOfBounds), nil
	}
	if i := slices.IndexFunc(presets, outOfBounds); i >= 0 {
		return nil, fmt.Errorf("DISABLE_PRESETS_MINUTES: %d is outside the allowed range %d-%d",
			presets[i], minMinutes, maxMinutes)
	}
	return presets, nil
}

// envString returns the trimmed value, treating an empty variable as unset.
func envString(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func envPositiveInt(key string, fallback int) (int, error) {
	raw := envString(key, "")
	if raw == "" {
		return fallback, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 {
		return 0, fmt.Errorf("%s must be a whole number of at least 1, got %q", key, raw)
	}
	return n, nil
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
