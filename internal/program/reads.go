package program

import (
	"context"

	"github.com/Adriani277/monzo-pot-splitter/internal/interpreter"
)

// WhoAmI chains reading and printing the authenticated user.
type WhoAmI struct {
	Read  interpreter.ReadWhoAmI
	Print interpreter.PrintWhoAmI
}

func (p WhoAmI) Run(ctx context.Context) error {
	got, err := p.Read.Read(ctx)
	if err != nil {
		return err
	}
	return p.Print.Print(got)
}

// Accounts chains listing and printing accounts.
type Accounts struct {
	Read  interpreter.ReadAccounts
	Print interpreter.PrintAccounts
}

func (p Accounts) Run(ctx context.Context) error {
	accounts, err := p.Read.Read(ctx)
	if err != nil {
		return err
	}
	return p.Print.Print(accounts)
}

// Balance chains Main Account selection, balance read and print.
type Balance struct {
	Account interpreter.SelectMainAccount
	Read    interpreter.ReadBalance
	Print   interpreter.PrintBalance
}

func (p Balance) Run(ctx context.Context, accountID string) error {
	account, err := p.Account.Select(ctx, accountID)
	if err != nil {
		return err
	}
	bal, err := p.Read.Read(ctx, account.ID)
	if err != nil {
		return err
	}
	return p.Print.Print(account.ID, bal)
}

// Pots chains Main Account selection, pot read and print.
type Pots struct {
	Account interpreter.SelectMainAccount
	Read    interpreter.ReadPots
	Print   interpreter.PrintPots
}

func (p Pots) Run(ctx context.Context, accountID string) error {
	account, err := p.Account.Select(ctx, accountID)
	if err != nil {
		return err
	}
	pots, err := p.Read.Read(ctx, account.ID)
	if err != nil {
		return err
	}
	return p.Print.Print(pots)
}

// Transactions chains since parsing, Main Account selection, listing and print.
type Transactions struct {
	Since   interpreter.ParseSince
	Account interpreter.SelectMainAccount
	Read    interpreter.ReadTransactions
	Print   interpreter.PrintTransactions
}

func (p Transactions) Run(ctx context.Context, accountID, sinceFlag string, limit int) error {
	since, err := p.Since.Parse(sinceFlag)
	if err != nil {
		return err
	}
	account, err := p.Account.Select(ctx, accountID)
	if err != nil {
		return err
	}
	txs, err := p.Read.Read(ctx, account.ID, since, limit)
	if err != nil {
		return err
	}
	return p.Print.Print(txs)
}
