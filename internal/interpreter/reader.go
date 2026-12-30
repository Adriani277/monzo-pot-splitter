package interpreter

import (
	"context"

	"github.com/Adriani277/monzo-pot-splitter/internal/service/monzo"
)

// Reader fetches Monzo data and applies read-side rules such as picking the Main Account.
type Reader struct {
	Monzo MonzoAPI
}

func (r Reader) WhoAmI(ctx context.Context) (monzo.WhoAmI, error) {
	return r.Monzo.WhoAmI(ctx)
}

func (r Reader) Accounts(ctx context.Context) ([]monzo.Account, error) {
	return r.Monzo.ListAccounts(ctx, "")
}

func (r Reader) MainAccount(ctx context.Context, accountID string) (monzo.Account, error) {
	accounts, err := r.Accounts(ctx)
	if err != nil {
		return monzo.Account{}, err
	}
	return DefaultMainAccount(accounts, accountID)
}

func (r Reader) Balance(ctx context.Context, accountID string) (monzo.Balance, error) {
	return r.Monzo.ReadBalance(ctx, accountID)
}

func (r Reader) Pots(ctx context.Context, accountID string) ([]monzo.Pot, error) {
	return r.Monzo.ListPots(ctx, accountID)
}

func (r Reader) Transactions(ctx context.Context, accountID, since string, limit int) ([]monzo.Transaction, error) {
	return r.Monzo.ListTransactions(ctx, monzo.ListTransactionsParams{
		AccountID:      accountID,
		Since:          since,
		Limit:          limit,
		ExpandMerchant: true,
	})
}
