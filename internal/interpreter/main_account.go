package interpreter

import (
	"context"
	"fmt"
	"strings"

	"github.com/Adriani277/monzo-pot-splitter/internal/service/monzo"
)

// SelectMainAccount picks the Main Account to read.
type SelectMainAccount struct {
	Monzo MonzoAPI
}

// Select returns the chosen account, or the single open uk_retail Main Account.
func (s SelectMainAccount) Select(ctx context.Context, accountID string) (monzo.Account, error) {
	accounts, err := s.Monzo.ListAccounts(ctx, "")
	if err != nil {
		return monzo.Account{}, err
	}
	return DefaultMainAccount(accounts, accountID)
}

// DefaultMainAccount picks the single open uk_retail Main Account, or the
// account named by id when the caller passed --account.
func DefaultMainAccount(accounts []monzo.Account, id string) (monzo.Account, error) {
	if id != "" {
		for _, a := range accounts {
			if a.ID == id {
				return a, nil
			}
		}
		return monzo.Account{}, fmt.Errorf("account %s not found", id)
	}

	var open []monzo.Account
	for _, a := range accounts {
		if a.Closed {
			continue
		}
		if a.Type == "" || a.Type == "uk_retail" {
			open = append(open, a)
		}
	}
	switch len(open) {
	case 1:
		return open[0], nil
	case 0:
		return monzo.Account{}, fmt.Errorf("no open uk_retail Main Account found; pass --account")
	default:
		ids := make([]string, len(open))
		for i, a := range open {
			ids[i] = a.ID
		}
		return monzo.Account{}, fmt.Errorf("several open uk_retail accounts (%s); pass --account", strings.Join(ids, ", "))
	}
}
