package cli

import (
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/Adriani277/monzo-pot-splitter/internal/monzo"
)

// FormatAccounts writes a human-readable accounts table.
func FormatAccounts(w io.Writer, accounts []monzo.Account) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "ID\tTYPE\tCLOSED\tDESCRIPTION")
	for _, a := range accounts {
		fmt.Fprintf(tw, "%s\t%s\t%t\t%s\n", a.ID, a.Type, a.Closed, a.Description)
	}
	return tw.Flush()
}

// FormatBalance writes a human-readable balance.
func FormatBalance(w io.Writer, b monzo.Balance) error {
	fmt.Fprintf(w, "Balance:       %s\n", b.Balance.FormatGBP())
	fmt.Fprintf(w, "Total balance: %s\n", b.TotalBalance.FormatGBP())
	fmt.Fprintf(w, "Spend today:   %s\n", b.SpendToday.FormatGBP())
	fmt.Fprintf(w, "Currency:      %s\n", b.Currency)
	return nil
}

// FormatPots writes a human-readable pots table.
func FormatPots(w io.Writer, pots []monzo.Pot) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "ID\tNAME\tBALANCE")
	for _, p := range pots {
		fmt.Fprintf(tw, "%s\t%s\t%s\n", p.ID, p.Name, p.Balance.FormatGBP())
	}
	return tw.Flush()
}

// FormatTransactions writes transactions with incoming payments marked
// and with the counterparty, description and id the Income Payment matcher will need.
func FormatTransactions(w io.Writer, txs []monzo.Transaction) error {
	tw := tabwriter.NewWriter(w, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "CREATED\tAMOUNT\tDIR\tCOUNTERPARTY\tDESCRIPTION\tID")
	for _, tx := range txs {
		dir := "out"
		if tx.Incoming() {
			dir = "incoming"
		}
		created := tx.Created.UTC().Format(time.RFC3339)
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\n",
			created,
			tx.Amount.FormatGBP(),
			dir,
			tx.CounterpartyName(),
			strings.TrimSpace(tx.Description),
			tx.ID,
		)
	}
	return tw.Flush()
}
