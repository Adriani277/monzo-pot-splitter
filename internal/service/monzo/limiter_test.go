package monzo

import (
	"context"
	"testing"
	"time"
)

func TestLimiterBurstThenRate(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	lim := NewLimiter(1, 5)
	lim.now = func() time.Time { return now }

	var slept []time.Duration
	lim.sleep = func(ctx context.Context, d time.Duration) error {
		slept = append(slept, d)
		now = now.Add(d)
		return nil
	}

	ctx := context.Background()
	for i := 0; i < 5; i++ {
		if err := lim.Wait(ctx); err != nil {
			t.Fatalf("burst wait %d: %v", i, err)
		}
	}
	if len(slept) != 0 {
		t.Fatalf("burst should not sleep, slept %v", slept)
	}

	if err := lim.Wait(ctx); err != nil {
		t.Fatalf("sixth wait: %v", err)
	}
	if len(slept) != 1 {
		t.Fatalf("expected one sleep after burst, got %v", slept)
	}
	if slept[0] < 900*time.Millisecond || slept[0] > 1100*time.Millisecond {
		t.Fatalf("sleep = %v, want about 1s at 1 req/s", slept[0])
	}
}
