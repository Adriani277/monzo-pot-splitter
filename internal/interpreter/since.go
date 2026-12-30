package interpreter

import (
	"fmt"
	"time"
)

// ParseSince turns --since into an RFC3339 timestamp.
type ParseSince struct {
	Clock Clock
}

// Parse accepts a relative duration such as 3d or an RFC3339 timestamp.
func (p ParseSince) Parse(value string) (string, error) {
	return parseSince(value, p.Clock.Now())
}

func parseSince(value string, now time.Time) (string, error) {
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
