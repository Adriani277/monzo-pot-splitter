package config

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestLoadDefaults(t *testing.T) {
	t.Setenv("MONZO_CLIENT_ID", "client_id")
	t.Setenv("MONZO_CLIENT_SECRET", "client_secret")
	t.Setenv("MONZO_REDIRECT_URI", "")
	t.Setenv("MPS_DATA_DIR", "")
	t.Setenv("MPS_RATE_PER_SECOND", "")
	t.Setenv("MPS_RATE_BURST", "")
	t.Setenv("XDG_DATA_HOME", "")

	home := t.TempDir()
	t.Setenv("HOME", home)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.ClientID != "client_id" {
		t.Fatalf("ClientID = %q", cfg.ClientID)
	}
	if cfg.ClientSecret != "client_secret" {
		t.Fatalf("ClientSecret = %q", cfg.ClientSecret)
	}
	if cfg.RedirectURI != "http://localhost:8080/callback" {
		t.Fatalf("RedirectURI = %q", cfg.RedirectURI)
	}
	if cfg.RatePerSecond != 1 {
		t.Fatalf("RatePerSecond = %v, want 1", cfg.RatePerSecond)
	}
	if cfg.RateBurst != 5 {
		t.Fatalf("RateBurst = %d, want 5", cfg.RateBurst)
	}

	wantDir := defaultDataDir(home, runtime.GOOS, "")
	if cfg.DataDir != wantDir {
		t.Fatalf("DataDir = %q, want %q", cfg.DataDir, wantDir)
	}
}

func TestLoadOverrides(t *testing.T) {
	dataDir := t.TempDir()
	t.Setenv("MONZO_CLIENT_ID", "id")
	t.Setenv("MONZO_CLIENT_SECRET", "secret")
	t.Setenv("MONZO_REDIRECT_URI", "http://127.0.0.1:9090/oauth")
	t.Setenv("MPS_DATA_DIR", dataDir)
	t.Setenv("MPS_RATE_PER_SECOND", "0.5")
	t.Setenv("MPS_RATE_BURST", "2")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.RedirectURI != "http://127.0.0.1:9090/oauth" {
		t.Fatalf("RedirectURI = %q", cfg.RedirectURI)
	}
	if cfg.DataDir != dataDir {
		t.Fatalf("DataDir = %q, want %q", cfg.DataDir, dataDir)
	}
	if cfg.RatePerSecond != 0.5 {
		t.Fatalf("RatePerSecond = %v, want 0.5", cfg.RatePerSecond)
	}
	if cfg.RateBurst != 2 {
		t.Fatalf("RateBurst = %d, want 2", cfg.RateBurst)
	}
}

func TestLoadRequiresClientCredentials(t *testing.T) {
	t.Setenv("MONZO_CLIENT_ID", "")
	t.Setenv("MONZO_CLIENT_SECRET", "")
	t.Setenv("MPS_DATA_DIR", t.TempDir())

	if _, err := Load(); err == nil {
		t.Fatal("expected error when client credentials are missing")
	}
}

func TestEnsureDataDirCreates0700(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "monzo-pot-splitter")
	if err := EnsureDataDir(dir); err != nil {
		t.Fatalf("EnsureDataDir: %v", err)
	}
	info, err := os.Stat(dir)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if !info.IsDir() {
		t.Fatal("expected directory")
	}
	if perm := info.Mode().Perm(); perm != 0o700 {
		t.Fatalf("perm = %o, want 0700", perm)
	}
}

func TestDefaultDataDir(t *testing.T) {
	t.Parallel()

	home := "/Users/ada"
	if got := defaultDataDir(home, "darwin", ""); got != "/Users/ada/Library/Application Support/monzo-pot-splitter" {
		t.Fatalf("darwin dir = %q", got)
	}
	if got := defaultDataDir(home, "linux", "/xdg/data"); got != "/xdg/data/monzo-pot-splitter" {
		t.Fatalf("xdg dir = %q", got)
	}
	if got := defaultDataDir(home, "linux", ""); got != "/Users/ada/.local/share/monzo-pot-splitter" {
		t.Fatalf("linux fallback dir = %q", got)
	}
}
