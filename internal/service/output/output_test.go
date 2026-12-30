package output

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/Adriani277/monzo-pot-splitter/internal/money"
	"github.com/Adriani277/monzo-pot-splitter/internal/service/monzo"
)

func TestTransactionsMarksIncoming(t *testing.T) {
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
	cli := &CLI{Out: &buf}
	if err := cli.Transactions(txs); err != nil {
		t.Fatalf("Transactions: %v", err)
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
