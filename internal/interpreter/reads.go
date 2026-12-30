package interpreter

import (
	"context"

	"github.com/Adriani277/monzo-pot-splitter/internal/service/monzo"
)

// ReadWhoAmI fetches the authenticated user.
type ReadWhoAmI struct{ Monzo MonzoAPI }

func (r ReadWhoAmI) Read(ctx context.Context) (monzo.WhoAmI, error) {
	return r.Monzo.WhoAmI(ctx)
}

// ReadAccounts lists accounts.
type ReadAccounts struct{ Monzo MonzoAPI }

func (r ReadAccounts) Read(ctx context.Context) ([]monzo.Account, error) {
	return r.Monzo.ListAccounts(ctx, "")
}

// ReadBalance reads the Main Account balance.
type ReadBalance struct{ Monzo MonzoAPI }

func (r ReadBalance) Read(ctx context.Context, accountID string) (monzo.Balance, error) {
	return r.Monzo.ReadBalance(ctx, accountID)
}

// ReadPots lists pots and relies on the Monzo service to drop deleted pots.
type ReadPots struct{ Monzo MonzoAPI }

func (r ReadPots) Read(ctx context.Context, accountID string) ([]monzo.Pot, error) {
	return r.Monzo.ListPots(ctx, accountID)
}

// ReadTransactions lists transactions for the Income Payment matcher fields.
type ReadTransactions struct{ Monzo MonzoAPI }

func (r ReadTransactions) Read(ctx context.Context, accountID, since string, limit int) ([]monzo.Transaction, error) {
	return r.Monzo.ListTransactions(ctx, monzo.ListTransactionsParams{
		AccountID:      accountID,
		Since:          since,
		Limit:          limit,
		ExpandMerchant: true,
	})
}
