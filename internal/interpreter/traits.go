// Package interpreter holds single-job business logic units.
// Interpreters may depend on services only.
package interpreter

import (
	"context"
	"time"

	"github.com/Adriani277/monzo-pot-splitter/internal/service/login"
	"github.com/Adriani277/monzo-pot-splitter/internal/service/monzo"
)

// MonzoAPI is the Monzo IO trait used by interpreters.
type MonzoAPI interface {
	AuthorizationURL(state string) string
	ExchangeCode(ctx context.Context, code string) (monzo.Tokens, error)
	Logout(ctx context.Context) error
	WhoAmI(ctx context.Context) (monzo.WhoAmI, error)
	ListAccounts(ctx context.Context, accountType string) ([]monzo.Account, error)
	ReadBalance(ctx context.Context, accountID string) (monzo.Balance, error)
	ListPots(ctx context.Context, accountID string) ([]monzo.Pot, error)
	ListTransactions(ctx context.Context, p monzo.ListTransactionsParams) ([]monzo.Transaction, error)
	WaitForApproval(ctx context.Context, timeout, interval time.Duration) error
}

// TokenDeleter deletes stored tokens.
type TokenDeleter interface {
	DeleteTokens() error
}

// LoginIO is the local OAuth callback trait.
type LoginIO interface {
	Start(redirectURI string) error
	Wait(ctx context.Context, timeout time.Duration) (login.Callback, error)
	Close() error
	OpenBrowser(authURL string)
}

// Clock is the time trait.
type Clock interface {
	Now() time.Time
}

// Output is the CLI printing trait.
type Output interface {
	Printf(format string, args ...any)
	Println(args ...any)
	WhoAmI(w monzo.WhoAmI) error
	Accounts(accounts []monzo.Account) error
	Balance(accountID string, b monzo.Balance) error
	Pots(pots []monzo.Pot) error
	Transactions(txs []monzo.Transaction) error
}
