package store

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestOpenCreatesDatabase0600AndMigrates(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "state.db")

	st, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })

	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Fatalf("perm = %o, want 0600", perm)
	}

	version, err := st.SchemaVersion()
	if err != nil {
		t.Fatalf("SchemaVersion: %v", err)
	}
	if version < 1 {
		t.Fatalf("schema version = %d, want at least 1", version)
	}
}

func TestSaveLoadDeleteTokens(t *testing.T) {
	st := openTestStore(t)

	want := Tokens{
		AccessToken:  "access-1",
		RefreshToken: "refresh-1",
		Expiry:       time.Date(2026, 12, 30, 18, 0, 0, 0, time.UTC),
		UserID:       "user_123",
		ClientID:     "client_123",
	}
	if err := st.SaveTokens(want); err != nil {
		t.Fatalf("SaveTokens: %v", err)
	}

	got, err := st.LoadTokens()
	if err != nil {
		t.Fatalf("LoadTokens: %v", err)
	}
	if got != want {
		t.Fatalf("LoadTokens = %+v, want %+v", got, want)
	}

	rotated := want
	rotated.AccessToken = "access-2"
	rotated.RefreshToken = "refresh-2"
	rotated.Expiry = want.Expiry.Add(6 * time.Hour)
	if err := st.SaveTokens(rotated); err != nil {
		t.Fatalf("SaveTokens rotate: %v", err)
	}
	got, err = st.LoadTokens()
	if err != nil {
		t.Fatalf("LoadTokens after rotate: %v", err)
	}
	if got != rotated {
		t.Fatalf("rotated tokens = %+v, want %+v", got, rotated)
	}

	if err := st.DeleteTokens(); err != nil {
		t.Fatalf("DeleteTokens: %v", err)
	}
	if _, err := st.LoadTokens(); err != ErrNoTokens {
		t.Fatalf("LoadTokens after delete: %v, want ErrNoTokens", err)
	}
}

func TestMigrationsAreAdditive(t *testing.T) {
	st := openTestStore(t)

	if err := st.SaveTokens(Tokens{
		AccessToken:  "access",
		RefreshToken: "refresh",
		Expiry:       time.Now().UTC().Truncate(time.Second),
		UserID:       "user",
		ClientID:     "client",
	}); err != nil {
		t.Fatalf("SaveTokens: %v", err)
	}

	if err := st.ApplyMigrations([]Migration{{
		Version: 2,
		SQL:     `CREATE TABLE splits (id TEXT PRIMARY KEY);`,
	}}); err != nil {
		t.Fatalf("ApplyMigrations: %v", err)
	}

	got, err := st.LoadTokens()
	if err != nil {
		t.Fatalf("LoadTokens after additive migration: %v", err)
	}
	if got.AccessToken != "access" {
		t.Fatalf("tokens lost after additive migration: %+v", got)
	}

	version, err := st.SchemaVersion()
	if err != nil {
		t.Fatalf("SchemaVersion: %v", err)
	}
	if version != 2 {
		t.Fatalf("schema version = %d, want 2", version)
	}
}

func openTestStore(t *testing.T) *Store {
	t.Helper()
	st, err := Open(filepath.Join(t.TempDir(), "state.db"))
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { _ = st.Close() })
	return st
}
