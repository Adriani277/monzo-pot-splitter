package cli

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/Adriani277/monzo-pot-splitter/internal/money"
	"github.com/Adriani277/monzo-pot-splitter/internal/monzo"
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
	got, err := ParseSince("3d", now)
	if err != nil {
		t.Fatalf("ParseSince 3d: %v", err)
	}
	if got != "2026-12-27T12:00:00Z" {
		t.Fatalf("3d = %q", got)
	}

	got, err = ParseSince("2026-12-01T00:00:00Z", now)
	if err != nil {
		t.Fatalf("ParseSince RFC3339: %v", err)
	}
	if got != "2026-12-01T00:00:00Z" {
		t.Fatalf("RFC3339 = %q", got)
	}
}

func TestFormatTransactionsMarksIncoming(t *testing.T) {
	t.Parallel()

	txs := []monzo.Transaction{
		{
			ID:          "tx_in",
			Amount:      money.Money(250000),
			Description: "ACME PAYROLL",
			Created:     time.Date(2026, 12, 28, 9, 0, 0, 0, time.UTC),
			Counterparty: &monzo.Counterparty{
				Name: "Acme Ltd",
			},
		},
		{
			ID:          "tx_out",
			Amount:      money.Money(-510),
			Description: "DELI",
			Created:     time.Date(2026, 12, 28, 12, 0, 0, 0, time.UTC),
		},
	}

	var buf bytes.Buffer
	if err := FormatTransactions(&buf, txs); err != nil {
		t.Fatalf("FormatTransactions: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "incoming") {
		t.Fatalf("expected incoming marker, got:\n%s", out)
	}
	if !strings.Contains(out, "Acme Ltd") || !strings.Contains(out, "ACME PAYROLL") || !strings.Contains(out, "tx_in") {
		t.Fatalf("expected counterparty, description and id, got:\n%s", out)
	}
	if !strings.Contains(out, "£2,500.00") || !strings.Contains(out, "-£5.10") {
		t.Fatalf("expected formatted amounts, got:\n%s", out)
	}
}

func TestVerifyState(t *testing.T) {
	t.Parallel()

	if err := VerifyState("abc", "abc"); err != nil {
		t.Fatalf("matching state: %v", err)
	}
	if err := VerifyState("abc", "nope"); err == nil {
		t.Fatal("expected mismatch error")
	}
	if err := VerifyState("abc", ""); err == nil {
		t.Fatal("expected missing state error")
	}
}
