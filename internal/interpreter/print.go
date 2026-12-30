package interpreter

import (
	"github.com/Adriani277/monzo-pot-splitter/internal/service/monzo"
)

// PrintWhoAmI writes whoami output.
type PrintWhoAmI struct{ Output Output }

func (p PrintWhoAmI) Print(v monzo.WhoAmI) error { return p.Output.WhoAmI(v) }

// PrintAccounts writes the accounts table.
type PrintAccounts struct{ Output Output }

func (p PrintAccounts) Print(v []monzo.Account) error { return p.Output.Accounts(v) }

// PrintBalance writes the balance.
type PrintBalance struct{ Output Output }

func (p PrintBalance) Print(accountID string, v monzo.Balance) error {
	return p.Output.Balance(accountID, v)
}

// PrintPots writes the pots table.
type PrintPots struct{ Output Output }

func (p PrintPots) Print(v []monzo.Pot) error { return p.Output.Pots(v) }

// PrintTransactions writes the transactions table.
type PrintTransactions struct{ Output Output }

func (p PrintTransactions) Print(v []monzo.Transaction) error { return p.Output.Transactions(v) }
