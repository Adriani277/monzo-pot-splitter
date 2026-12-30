package cli

import (
	"crypto/subtle"
	"fmt"
	"strings"
	"time"

	"github.com/Adriani277/monzo-pot-splitter/internal/monzo"
)

// DefaultMainAccount picks the single open uk_retail Main Account, or the
// account named by id when the caller passed --account.
func DefaultMainAccount(accounts []monzo.Account, id string) (monzo.Account, error) {
	if id != "" {
		for _, a := range accounts {
			if a.ID == id {
				return a, nil
			}
		}
		return monzo.Account{}, fmt.Errorf("account %s not found", id)
	}

	var open []monzo.Account
	for _, a := range accounts {
		if a.Closed {
			continue
		}
		if a.Type == "" || a.Type == "uk_retail" {
			open = append(open, a)
		}
	}
	switch len(open) {
	case 1:
		return open[0], nil
	case 0:
		return monzo.Account{}, fmt.Errorf("no open uk_retail Main Account found; pass --account")
	default:
		ids := make([]string, len(open))
		for i, a := range open {
			ids[i] = a.ID
		}
		return monzo.Account{}, fmt.Errorf("several open uk_retail accounts (%s); pass --account", strings.Join(ids, ", "))
	}
}

// ParseSince accepts a relative duration such as 3d or an RFC3339 timestamp.
func ParseSince(value string, now time.Time) (string, error) {
	if value == "" {
		return "", nil
	}
	if t, err := time.Parse(time.RFC3339, value); err == nil {
		return t.UTC().Format(time.RFC3339), nil
	}
	if len(value) < 2 {
		return "", fmt.Errorf("invalid --since %q: use 3d, 24h or an RFC3339 timestamp", value)
	}
	unit := value[len(value)-1]
	n := 0
	if _, err := fmt.Sscanf(value[:len(value)-1], "%d", &n); err != nil || n < 0 {
		return "", fmt.Errorf("invalid --since %q: use 3d, 24h or an RFC3339 timestamp", value)
	}
	var d time.Duration
	switch unit {
	case 'd':
		d = time.Duration(n) * 24 * time.Hour
	case 'h':
		d = time.Duration(n) * time.Hour
	case 'm':
		d = time.Duration(n) * time.Minute
	default:
		return "", fmt.Errorf("invalid --since %q: use 3d, 24h or an RFC3339 timestamp", value)
	}
	return now.Add(-d).UTC().Format(time.RFC3339), nil
}

// VerifyState checks the OAuth state returned on the redirect.
func VerifyState(want, got string) error {
	if got == "" {
		return fmt.Errorf("missing state on callback")
	}
	if subtle.ConstantTimeCompare([]byte(got), []byte(want)) != 1 {
		return fmt.Errorf("state mismatch: possible CSRF, aborting login")
	}
	return nil
}
