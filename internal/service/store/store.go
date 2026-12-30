// Package store keeps app-owned state in a SQLite file (ADR 0004).
package store

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"time"

	_ "modernc.org/sqlite"
)

// ErrNoTokens is returned when the tokens table is empty.
var ErrNoTokens = errors.New("no stored tokens")

// Tokens is the OAuth token pair persisted after login or refresh.
type Tokens struct {
	AccessToken  string
	RefreshToken string
	Expiry       time.Time
	UserID       string
	ClientID     string
}

// Migration is one additive schema change.
type Migration struct {
	Version int
	SQL     string
}

// Store is the SQLite state database.
type Store struct {
	db *sql.DB
}

var initialMigrations = []Migration{
	{
		Version: 1,
		SQL: `
CREATE TABLE tokens (
	id INTEGER PRIMARY KEY CHECK (id = 1),
	access_token TEXT NOT NULL,
	refresh_token TEXT NOT NULL,
	expiry TEXT NOT NULL,
	user_id TEXT NOT NULL,
	client_id TEXT NOT NULL
);`,
	},
}

// Open creates or opens the state database, applies pending migrations,
// and restricts the file mode to 0600.
func Open(path string) (*Store, error) {
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return nil, fmt.Errorf("create state db: %w", err)
	}
	_ = f.Close()
	if err := os.Chmod(path, 0o600); err != nil {
		return nil, fmt.Errorf("chmod state db: %w", err)
	}

	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	db.SetMaxOpenConns(1)

	st := &Store{db: db}
	if err := st.ensureMigrationsTable(); err != nil {
		_ = db.Close()
		return nil, err
	}
	if err := st.ApplyMigrations(initialMigrations); err != nil {
		_ = db.Close()
		return nil, err
	}
	if err := os.Chmod(path, 0o600); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("chmod state db: %w", err)
	}
	return st, nil
}

// Close closes the database.
func (s *Store) Close() error {
	return s.db.Close()
}

// SchemaVersion returns the highest applied migration version.
func (s *Store) SchemaVersion() (int, error) {
	var version sql.NullInt64
	if err := s.db.QueryRow(`SELECT MAX(version) FROM schema_migrations`).Scan(&version); err != nil {
		return 0, err
	}
	if !version.Valid {
		return 0, nil
	}
	return int(version.Int64), nil
}

// ApplyMigrations applies any migrations whose version is not yet recorded.
// Migrations are additive: later versions add tables or columns and leave
// existing data in place.
func (s *Store) ApplyMigrations(migrations []Migration) error {
	current, err := s.SchemaVersion()
	if err != nil {
		return err
	}
	for _, m := range migrations {
		if m.Version <= current {
			continue
		}
		tx, err := s.db.Begin()
		if err != nil {
			return err
		}
		if _, err := tx.Exec(m.SQL); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("migration %d: %w", m.Version, err)
		}
		if _, err := tx.Exec(
			`INSERT INTO schema_migrations (version, applied_at) VALUES (?, ?)`,
			m.Version,
			time.Now().UTC().Format(time.RFC3339),
		); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("record migration %d: %w", m.Version, err)
		}
		if err := tx.Commit(); err != nil {
			return err
		}
		current = m.Version
	}
	return nil
}

// SaveTokens writes the token pair in a single transaction so a rotated
// refresh token is never lost between delete and insert.
func (s *Store) SaveTokens(t Tokens) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	_, err = tx.Exec(`
INSERT INTO tokens (id, access_token, refresh_token, expiry, user_id, client_id)
VALUES (1, ?, ?, ?, ?, ?)
ON CONFLICT(id) DO UPDATE SET
	access_token = excluded.access_token,
	refresh_token = excluded.refresh_token,
	expiry = excluded.expiry,
	user_id = excluded.user_id,
	client_id = excluded.client_id
`, t.AccessToken, t.RefreshToken, t.Expiry.UTC().Format(time.RFC3339Nano), t.UserID, t.ClientID)
	if err != nil {
		_ = tx.Rollback()
		return fmt.Errorf("save tokens: %w", err)
	}
	return tx.Commit()
}

// LoadTokens returns the stored token pair.
func (s *Store) LoadTokens() (Tokens, error) {
	var t Tokens
	var expiry string
	err := s.db.QueryRow(`
SELECT access_token, refresh_token, expiry, user_id, client_id
FROM tokens WHERE id = 1
`).Scan(&t.AccessToken, &t.RefreshToken, &expiry, &t.UserID, &t.ClientID)
	if errors.Is(err, sql.ErrNoRows) {
		return Tokens{}, ErrNoTokens
	}
	if err != nil {
		return Tokens{}, err
	}
	parsed, err := time.Parse(time.RFC3339Nano, expiry)
	if err != nil {
		return Tokens{}, fmt.Errorf("parse token expiry: %w", err)
	}
	t.Expiry = parsed
	return t, nil
}

// DeleteTokens removes the stored token pair.
func (s *Store) DeleteTokens() error {
	_, err := s.db.Exec(`DELETE FROM tokens`)
	return err
}

func (s *Store) ensureMigrationsTable() error {
	_, err := s.db.Exec(`
CREATE TABLE IF NOT EXISTS schema_migrations (
	version INTEGER PRIMARY KEY,
	applied_at TEXT NOT NULL
)`)
	if err != nil {
		return fmt.Errorf("create schema_migrations: %w", err)
	}
	return nil
}
