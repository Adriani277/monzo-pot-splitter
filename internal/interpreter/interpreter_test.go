package interpreter

import (
	"testing"
	"time"

	"github.com/Adriani277/monzo-pot-splitter/internal/service/monzo"
)

func TestDefaultMainAccount(t *testing.T) {
	t.Parallel()

	one := []monzo.Account{
		{ID: "acc_joint", Type: "uk_retail_joint", Closed: false},
		{ID: "acc_main", Type: "uk_retail", Closed: false},
		{ID: "acc_closed", Type: "uk_retail", Closed: true},
	}
	got, err := DefaultMainAccount(one, "")
	if err != nil {
		t.Fatalf("DefaultMainAccount: %v", err)
	}
	if got.ID != "acc_main" {
		t.Fatalf("got %q, want acc_main", got.ID)
	}

	if _, err := DefaultMainAccount(one, "acc_joint"); err != nil {
		t.Fatalf("explicit account: %v", err)
	}

	several := []monzo.Account{
		{ID: "acc_a", Type: "uk_retail", Closed: false},
		{ID: "acc_b", Type: "uk_retail", Closed: false},
	}
	if _, err := DefaultMainAccount(several, ""); err == nil {
		t.Fatal("expected error when several open uk_retail accounts exist")
	}
}

func TestParseSince(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	got, err := parseSince("3d", now)
	if err != nil {
		t.Fatalf("ParseSince 3d: %v", err)
	}
	if got != "2026-12-27T12:00:00Z" {
		t.Fatalf("3d = %q", got)
	}

	got, err = parseSince("2026-12-01T00:00:00Z", now)
	if err != nil {
		t.Fatalf("ParseSince RFC3339: %v", err)
	}
	if got != "2026-12-01T00:00:00Z" {
		t.Fatalf("RFC3339 = %q", got)
	}
}

func TestVerifyOAuthState(t *testing.T) {
	t.Parallel()

	v := VerifyOAuthState{}
	if err := v.Check("abc", "abc"); err != nil {
		t.Fatalf("matching state: %v", err)
	}
	if err := v.Check("abc", "nope"); err == nil {
		t.Fatal("expected mismatch error")
	}
	if err := v.Check("abc", ""); err == nil {
		t.Fatal("expected missing state error")
	}
}
