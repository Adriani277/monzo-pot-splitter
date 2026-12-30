package program

import (
	"context"

	"github.com/Adriani277/monzo-pot-splitter/internal/interpreter"
)

// WhoAmI reads and prints the authenticated user.
type WhoAmI struct {
	Read  interpreter.Reader
	Print interpreter.Printer
}

func (p WhoAmI) Run(ctx context.Context) error {
	got, err := p.Read.WhoAmI(ctx)
	if err != nil {
		return err
	}
	return p.Print.WhoAmI(got)
}

// Accounts lists and prints accounts.
type Accounts struct {
	Read  interpreter.Reader
	Print interpreter.Printer
}

func (p Accounts) Run(ctx context.Context) error {
	accounts, err := p.Read.Accounts(ctx)
	if err != nil {
		return err
	}
	return p.Print.Accounts(accounts)
}

// Balance picks the Main Account, then reads and prints the balance.
type Balance struct {
	Read  interpreter.Reader
	Print interpreter.Printer
}

func (p Balance) Run(ctx context.Context, accountID string) error {
	account, err := p.Read.MainAccount(ctx, accountID)
	if err != nil {
		return err
	}
	bal, err := p.Read.Balance(ctx, account.ID)
	if err != nil {
		return err
	}
	return p.Print.Balance(account.ID, bal)
}

// Pots picks the Main Account, then reads and prints pots.
type Pots struct {
	Read  interpreter.Reader
	Print interpreter.Printer
}

func (p Pots) Run(ctx context.Context, accountID string) error {
	account, err := p.Read.MainAccount(ctx, accountID)
	if err != nil {
		return err
	}
	pots, err := p.Read.Pots(ctx, account.ID)
	if err != nil {
		return err
	}
	return p.Print.Pots(pots)
}

// Transactions parses --since, picks the Main Account, then lists and prints transactions.
type Transactions struct {
	Since interpreter.ParseSince
	Read  interpreter.Reader
	Print interpreter.Printer
}

func (p Transactions) Run(ctx context.Context, accountID, sinceFlag string, limit int) error {
	since, err := p.Since.Parse(sinceFlag)
	if err != nil {
		return err
	}
	account, err := p.Read.MainAccount(ctx, accountID)
	if err != nil {
		return err
	}
	txs, err := p.Read.Transactions(ctx, account.ID, since, limit)
	if err != nil {
		return err
	}
	return p.Print.Transactions(txs)
}
