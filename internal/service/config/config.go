// Package config loads process settings from environment variables.
// Secrets stay in the environment and never in config.json (ADR 0004).
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
)

const (
	defaultRedirectURI   = "http://localhost:8080/callback"
	defaultRatePerSecond = 1.0
	defaultRateBurst     = 5
	appDirName           = "monzo-pot-splitter"
)

// Config is the runtime configuration for the read-only CLI.
type Config struct {
	ClientID      string
	ClientSecret  string
	RedirectURI   string
	DataDir       string
	RatePerSecond float64
	RateBurst     int
}

// Load reads configuration from the environment.
func Load() (Config, error) {
	cfg := Config{
		ClientID:      os.Getenv("MONZO_CLIENT_ID"),
		ClientSecret:  os.Getenv("MONZO_CLIENT_SECRET"),
		RedirectURI:   os.Getenv("MONZO_REDIRECT_URI"),
		DataDir:       os.Getenv("MPS_DATA_DIR"),
		RatePerSecond: defaultRatePerSecond,
		RateBurst:     defaultRateBurst,
	}
	if cfg.ClientID == "" || cfg.ClientSecret == "" {
		return Config{}, fmt.Errorf("MONZO_CLIENT_ID and MONZO_CLIENT_SECRET must be set")
	}
	if cfg.RedirectURI == "" {
		cfg.RedirectURI = defaultRedirectURI
	}
	if cfg.DataDir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return Config{}, fmt.Errorf("resolve home directory: %w", err)
		}
		cfg.DataDir = defaultDataDir(home, runtime.GOOS, os.Getenv("XDG_DATA_HOME"))
	}
	if v := os.Getenv("MPS_RATE_PER_SECOND"); v != "" {
		rate, err := strconv.ParseFloat(v, 64)
		if err != nil || rate <= 0 {
			return Config{}, fmt.Errorf("MPS_RATE_PER_SECOND must be a positive number")
		}
		cfg.RatePerSecond = rate
	}
	if v := os.Getenv("MPS_RATE_BURST"); v != "" {
		burst, err := strconv.Atoi(v)
		if err != nil || burst < 1 {
			return Config{}, fmt.Errorf("MPS_RATE_BURST must be an integer >= 1")
		}
		cfg.RateBurst = burst
	}
	return cfg, nil
}

// EnsureDataDir creates the data directory with mode 0700.
func EnsureDataDir(dir string) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("create data dir: %w", err)
	}
	if err := os.Chmod(dir, 0o700); err != nil {
		return fmt.Errorf("chmod data dir: %w", err)
	}
	return nil
}

// DBPath is the SQLite state file inside the data directory.
func DBPath(dataDir string) string {
	return filepath.Join(dataDir, "state.db")
}

func defaultDataDir(home, goos, xdgDataHome string) string {
	if goos == "darwin" {
		return filepath.Join(home, "Library", "Application Support", appDirName)
	}
	if xdgDataHome != "" {
		return filepath.Join(xdgDataHome, appDirName)
	}
	return filepath.Join(home, ".local", "share", appDirName)
}
