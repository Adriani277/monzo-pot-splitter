// Package output is the IO service for CLI printing.
package output

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
	"time"

	"github.com/Adriani277/monzo-pot-splitter/internal/service/monzo"
)

// Writer is the output trait.
type Writer interface {
	Printf(format string, args ...any)
	Println(args ...any)
	JSON(v any) error
	Accounts(accounts []monzo.Account) error
	Balance(accountID string, b monzo.Balance) error
	Pots(pots []monzo.Pot) error
	Transactions(txs []monzo.Transaction) error
	WhoAmI(w monzo.WhoAmI) error
}

// CLI writes human-readable or JSON output.
type CLI struct {
	Out    io.Writer
	AsJSON bool
}

// Printf writes formatted text.
func (c *CLI) Printf(format string, args ...any) {
	fmt.Fprintf(c.Out, format, args...)
}

// Println writes a line.
func (c *CLI) Println(args ...any) {
	fmt.Fprintln(c.Out, args...)
}

// JSON writes indented JSON.
func (c *CLI) JSON(v any) error {
	enc := json.NewEncoder(c.Out)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

// WhoAmI prints the authenticated user.
func (c *CLI) WhoAmI(w monzo.WhoAmI) error {
	if c.AsJSON {
		return c.JSON(w)
	}
	fmt.Fprintf(c.Out, "Authenticated: %t\nUser ID:       %s\nClient ID:     %s\n", w.Authenticated, w.UserID, w.ClientID)
	return nil
}

// Accounts prints the accounts table.
func (c *CLI) Accounts(accounts []monzo.Account) error {
	if c.AsJSON {
		return c.JSON(accounts)
	}
	tw := tabwriter.NewWriter(c.Out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "ID\tTYPE\tCLOSED\tDESCRIPTION")
	for _, a := range accounts {
		fmt.Fprintf(tw, "%s\t%s\t%t\t%s\n", a.ID, a.Type, a.Closed, a.Description)
	}
	return tw.Flush()
}

// Balance prints Main Account balances.
func (c *CLI) Balance(accountID string, b monzo.Balance) error {
	if c.AsJSON {
		return c.JSON(b)
	}
	fmt.Fprintf(c.Out, "Main Account: %s\n", accountID)
	fmt.Fprintf(c.Out, "Balance:       %s\n", b.Balance.FormatGBP())
	fmt.Fprintf(c.Out, "Total balance: %s\n", b.TotalBalance.FormatGBP())
	fmt.Fprintf(c.Out, "Spend today:   %s\n", b.SpendToday.FormatGBP())
	fmt.Fprintf(c.Out, "Currency:      %s\n", b.Currency)
	return nil
}

// Pots prints the pots table.
func (c *CLI) Pots(pots []monzo.Pot) error {
	if c.AsJSON {
		return c.JSON(pots)
	}
	tw := tabwriter.NewWriter(c.Out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "ID\tNAME\tBALANCE")
	for _, p := range pots {
		fmt.Fprintf(tw, "%s\t%s\t%s\n", p.ID, p.Name, p.Balance.FormatGBP())
	}
	return tw.Flush()
}

// Transactions prints transactions with incoming payments marked.
func (c *CLI) Transactions(txs []monzo.Transaction) error {
	if c.AsJSON {
		return c.JSON(txs)
	}
	tw := tabwriter.NewWriter(c.Out, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "CREATED\tAMOUNT\tDIR\tCOUNTERPARTY\tDESCRIPTION\tID")
	for _, tx := range txs {
		dir := "out"
		if tx.Incoming() {
			dir = "incoming"
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\n",
			tx.Created.UTC().Format(time.RFC3339),
			tx.Amount.FormatGBP(),
			dir,
			tx.CounterpartyName(),
			strings.TrimSpace(tx.Description),
			tx.ID,
		)
	}
	return tw.Flush()
}
